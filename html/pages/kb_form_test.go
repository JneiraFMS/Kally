package pages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	domainkb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
)

func TestPageKBCreateUnifiedEditor(t *testing.T) {
	html := renderedPage(t, PageKBCreate("/kb/new"))
	for _, want := range []string{
		`<title>Nouvelle fiche</title>`,
		`data-editor-mode="incident"`, `data-editor-mode="note"`,
		`>Incident SAP<`, `>Note libre<`,
		`data-preview-target="edit"`, `data-preview-target="preview"`,
		`>Édition<`, `>Aperçu<`,
		`id="form-edit-pane"`, `id="form-preview-pane"`,
		`id="preview-erreur"`, `id="preview-notes"`, `id="preview-resolution"`, `id="preview-titre"`,
		`action="/kb"`, `method="post"`, `data-editor-form="1"`, `data-mode="incident"`,
		`name="id"`, `name="module"`, `name="tcodes"`, `name="erreur"`, `name="titre"`,
		`name="tags"`, `name="link"`, `name="notes"`, `name="resolution"`,
		`data-image-paste`,
		`id="kb-local-save"`, `data-local-block`, `data-local-connect`,
		`data-field-message-for="field-id"`, `data-field-message-for="field-notes"`,
		`id="reponse-serveur"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("éditeur création sans %q", want)
		}
	}
	if !strings.Contains(html, `class="editor-field" data-mode-field="note" hidden`) {
		t.Errorf("le champ Titre (mode Note) doit être masqué par défaut en mode Incident")
	}
	if strings.Contains(html, "hx-post") || strings.Contains(html, "window.confirm") {
		t.Errorf("l'éditeur ne doit dépendre ni de htmx ni d'un dialogue navigateur")
	}
}

func TestPageKBCreateQuickUsesSameUnifiedEditorInNoteMode(t *testing.T) {
	html := renderedPage(t, PageKBCreateQuick("/kb/new/quick"))
	for _, want := range []string{
		`data-editor-mode="incident"`, `data-editor-mode="note"`,
		`data-mode="note"`, `action="/kb/quick"`, `name="titre"`, `name="notes"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("éditeur note libre sans %q", want)
		}
	}
	if !strings.Contains(html, `class="editor-field" data-mode-field="incident" hidden`) {
		t.Errorf("les champs Incident doivent être masqués en mode Note libre")
	}
	if !strings.Contains(html, `class="editor-field" data-mode-field="note"`) ||
		strings.Contains(html, `class="editor-field" data-mode-field="note" hidden`) {
		t.Errorf("le champ Titre doit être visible en mode Note libre")
	}
}

func TestPageKBCreateWithPreservesValuesAndMessage(t *testing.T) {
	html := renderedPage(t, PageKBCreateWith("/kb/new", FormulaireKB{
		Valeurs: map[string]string{
			"id": "KB-0001", "module": "MM", "tcodes": "ME21N", "erreur": "Erreur saisie",
			"tags": "demo", "link": "https://example.test", "notes": "Notes saisies",
			"resolution": "Résolution saisie",
		},
		Message: gomponents.Text("La KB KB-0001 existe déjà."),
	}))
	for _, want := range []string{
		`value="KB-0001"`, `value="MM"`, `value="ME21N"`,
		`Erreur saisie`, `value="demo"`, `value="https://example.test"`,
		`Notes saisies`, `Résolution saisie`, `La KB KB-0001 existe déjà.`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("re-rendu après erreur sans %q", want)
		}
	}
}

func TestPageKBEditPrefilledReadonlyAndNoLocalToggle(t *testing.T) {
	k := sampleKB(t, "KB-0001", "Message d'erreur", "Notes", "Résolution", "mm", "cc_flow")
	k.Module = ""
	k.Titre = "Titre note"
	k.TCodes = []string{"ME21N", "ME22N"}
	k.Link = "https://example.test/x"
	k.Modified = time.Date(2026, 11, 4, 0, 0, 0, 0, time.UTC)
	html := renderedPage(t, PageKBEdit("/kb/edit", k))
	for _, want := range []string{
		`<title>Modifier KB-0001</title>`,
		`action="/kb/edit"`, `value="KB-0001"`, `readonly`, `input-readonly`,
		`value="ME21N, ME22N"`, `Message d&#39;erreur`,
		`Notes`, `Résolution`, `value="mm cc_flow"`, `value="https://example.test/x"`,
		`data-mode="incident"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("éditeur modification sans %q", want)
		}
	}
	if strings.Contains(html, `value="MM"`) {
		t.Errorf("le champ Module ne doit pas être prérempli depuis les tags")
	}
	if strings.Contains(html, "kb-local-save") || strings.Contains(html, "data-local-save") {
		t.Errorf("l'édition d'une fiche partagée ne doit pas proposer l'enregistrement local")
	}
}

func TestPageKBEditNoteModeSelection(t *testing.T) {
	k := sampleKB(t, "NOTE1", "", "Contenu de la note", "", "sap")
	k.Titre = "Ma note"
	html := renderedPage(t, PageKBEdit("/kb/edit", k))
	for _, want := range []string{`data-mode="note"`, `value="Ma note"`} {
		if !strings.Contains(html, want) {
			t.Errorf("édition note libre sans %q", want)
		}
	}
}

func TestJournalFormPreviewTabs(t *testing.T) {
	html := renderedPage(t, PageJournalCreateWith("/journal/new", FormulaireJournal{}))
	for _, want := range []string{
		`action="/journal"`, `name="date"`, `name="content"`, `data-image-paste`,
		`data-preview-target="edit"`, `data-preview-target="preview"`,
		`id="form-preview-pane"`, `id="preview-notes"`, `id="form-edit-pane"`,
		`data-field-message-for="field-date"`, `data-field-message-for="field-content"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("formulaire journal sans %q", want)
		}
	}
	if strings.Contains(html, `id="preview-resolution"`) {
		t.Errorf("le formulaire journal ne doit pas avoir de section Résolution d'aperçu")
	}
}

func TestEditorAssetsWiring(t *testing.T) {
	editorJS := readAsset(t, "editor.js")
	for _, want := range []string{
		`/kb/local/render`, `preview-erreur`, `preview-titre`, `preview-notes`, `preview-resolution`,
		`data-editor-mode`, `data-mode-field`, `textContent`, `JSON.stringify({ notes: notes, resolution: resolution })`,
	} {
		if !strings.Contains(editorJS, want) {
			t.Errorf("editor.js sans %q", want)
		}
	}
	// L'erreur n'est jamais envoyée au pipeline Markdown.
	if strings.Contains(editorJS, "erreur:") {
		t.Errorf("editor.js ne doit pas envoyer la trace Erreur au rendu Markdown")
	}
	appJS := readAsset(t, "app.js")
	for _, mod := range []string{"./kb.js", "./editor.js", "./graph.js", "./journal.js", "./cheatsheet.js"} {
		if !strings.Contains(appJS, `import("`+mod+`")`) {
			t.Errorf("app.js n'initialise pas %s", mod)
		}
	}
}

func readAsset(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", name))
	if err != nil {
		t.Fatalf("asset %s introuvable: %v", name, err)
	}
	return string(data)
}

// Garde-fous de compilation du contrat de service (les champs optionnels
// Titre/Module/TCodes/Link traversent le use case jusqu'au format fichier).
func TestKBEditorMetadataNormalization(t *testing.T) {
	if got := domainkb.NormalizeModule("  Materials   Management "); got != "Materials Management" {
		t.Errorf("NormalizeModule(Materials Management) = %q", got)
	}
	if got := domainkb.NormalizeModule("SAP MM"); got != "SAP MM" {
		t.Errorf("NormalizeModule(SAP MM) = %q, want SAP MM (texte libre)", got)
	}
	if codes := domainkb.NormalizeTCodes("me21n, /nME22N ME21N"); len(codes) != 2 || codes[0] != "ME21N" || codes[1] != "ME22N" {
		t.Errorf("NormalizeTCodes() = %v", codes)
	}
	k := sampleKB(t, "K1", "e", "n", "", "sap")
	k.TCodes = []string{"ME21N"}
	if codes := domainkb.KBTCodes(k); len(codes) == 0 || codes[0] != "ME21N" {
		t.Errorf("KBTCodes() doit inclure les T-codes explicites : %v", codes)
	}
}
