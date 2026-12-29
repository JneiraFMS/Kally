package elements

import (
	"bytes"
	"strings"
	"testing"

	"maragu.dev/gomponents"
)

func renderHTML(t *testing.T, node gomponents.Node) string {
	t.Helper()
	var buf bytes.Buffer
	if err := node.Render(&buf); err != nil {
		t.Fatalf("Render() inattendu: %v", err)
	}
	return buf.String()
}

// TestFormCustomWithActionHasNativeFallback : le formulaire est un POST natif
// (action + method) sans dépendance htmx.
func TestFormCustomWithActionHasNativeFallback(t *testing.T) {
	html := renderHTML(t, FormCustomWithAction(
		[]ChampFormulaire{{Nom: "id", Type: "text", Label: "Identifiant :"}},
		"/kb",
		"Enregistrer",
	))
	for _, want := range []string{
		`action="/kb"`,
		`method="post"`,
		`<button type="submit"`,
		`class="btn btn-primary"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("formulaire sans %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "hx-") {
		t.Errorf("le formulaire ne doit plus dépendre de htmx:\n%s", html)
	}
}

func TestInputCustomHasStableFieldIDAndBoundLabel(t *testing.T) {
	for _, champ := range []ChampFormulaire{
		{Nom: "id", Type: "text", Label: "ID"},
		{Nom: "notes", Type: "textarea", Label: "Notes"},
	} {
		html := renderHTML(t, InputCustom(champ))
		for _, want := range []string{
			`<label for="field-` + champ.Nom + `"`,
			`id="field-` + champ.Nom + `"`,
			`class="field-label"`,
			`data-field-message-for="field-` + champ.Nom + `"`,
			`class="field-message"`,
			`aria-live="polite"`,
		} {
			if !strings.Contains(html, want) {
				t.Errorf("champ %q sans %q:\n%s", champ.Nom, want, html)
			}
		}
	}
}

func TestInputCustomVariantClasses(t *testing.T) {
	textarea := renderHTML(t, InputCustom(ChampFormulaire{Nom: "erreur", Type: "textarea", Label: "Erreur", Mono: true, Rows: 8}))
	for _, want := range []string{`rows="8"`, `class="input textarea input-mono"`} {
		if !strings.Contains(textarea, want) {
			t.Errorf("textarea mono sans %q:\n%s", want, textarea)
		}
	}
	if strings.Contains(textarea, "resize: none") || strings.Contains(textarea, "resize:none") {
		t.Errorf("le textarea doit rester redimensionnable")
	}

	readonly := renderHTML(t, InputCustom(ChampFormulaire{Nom: "id", Type: "text", Label: "ID", Valeur: "KB-0001", LectureSeule: true}))
	if !strings.Contains(readonly, `class="input input-readonly"`) || !strings.Contains(readonly, "readonly") {
		t.Errorf("champ lecture seule incorrect:\n%s", readonly)
	}
	if got := strings.Count(readonly, `class="`); got != 4 {
		t.Errorf("attribut class émis %d fois, want 4 (field, label, input, field-message):\n%s", got, readonly)
	}
	start := strings.Index(readonly, "<input")
	tag := readonly[start:]
	if end := strings.Index(tag, ">"); end >= 0 {
		tag = tag[:end+1]
	}
	if strings.Count(tag, `class="`) != 1 {
		t.Errorf("le contrôle input doit porter exactement un attribut class:\n%s", tag)
	}
}

func TestInputCustomSelect(t *testing.T) {
	html := renderHTML(t, InputCustom(ChampFormulaire{
		Nom:    "kind",
		Type:   "select",
		Label:  "Type",
		Valeur: "resolu",
		Choix: []Choix{
			{Valeur: "note", Libelle: "Note"},
			{Valeur: "resolu", Libelle: "Résolu"},
		},
	}))
	for _, want := range []string{
		`<select`,
		`name="kind"`,
		`id="field-kind"`,
		`class="select"`,
		`<option value="resolu" selected`,
		`Résolu`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("select sans %q:\n%s", want, html)
		}
	}
}
