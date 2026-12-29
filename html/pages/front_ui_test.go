package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"
)

// TestFormPreviewPaneAllForms : chaque formulaire (KB complète, KB libre,
// journal) expose la bascule Édition / Aperçu et un panneau d'aperçu dont
// les sections dérivent des champs présents ; le script lit les valeurs de
// l'édition et rend le markdown via le serveur (/kb/local/render).
func TestFormPreviewPaneAllForms(t *testing.T) {
	cases := []struct {
		name        string
		page        string
		wantErreur  bool
		wantNotes   bool
		wantResol   bool
		wantNoExtra string
	}{
		{name: "kb complète", page: renderedPage(t, PageKBCreate("/kb/new")), wantErreur: true, wantNotes: true, wantResol: true},
		{name: "kb libre", page: renderedPage(t, PageKBCreateQuick("/kb/new/quick")), wantNotes: true},
		{name: "journal", page: renderedPage(t, PageJournalCreateWith("/journal/new", FormulaireJournal{})), wantNotes: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			for _, want := range []string{
				`data-preview-target="edit"`,
				`data-preview-target="preview"`,
				`aria-pressed="true"`,
				`aria-pressed="false"`,
				`id="form-edit-pane"`,
				`id="form-preview-pane"`,
				"grz-form-preview",
				`fetch("/kb/local/render"`,
				"JSON.stringify({ notes: notes, resolution: resolution })",
				`id="preview-notes"`,
			} {
				if !strings.Contains(tc.page, want) {
					t.Errorf("aperçu manquant: %q", want)
				}
			}
			if got := strings.Contains(tc.page, `id="preview-erreur"`); got != tc.wantErreur {
				t.Errorf("section Erreur d'aperçu = %v, want %v", got, tc.wantErreur)
			}
			if got := strings.Contains(tc.page, `id="preview-resolution"`); got != tc.wantResol {
				t.Errorf("section Résolution d'aperçu = %v, want %v", got, tc.wantResol)
			}
		})
	}
}

// TestFormPreviewErrurNeverSentToMarkdown : la trace Erreur est rendue en
// mono dans l'aperçu et n'entre jamais dans le body JSON du rendu markdown.
func TestFormPreviewErrurNeverSentToMarkdown(t *testing.T) {
	if strings.Contains(formPreviewScript, "erreur:") || strings.Contains(formPreviewScript, "notes: notes, resolution: resolution, erreur") {
		t.Errorf("la trace Erreur ne doit pas être envoyée au pipeline markdown")
	}
	if !strings.Contains(formPreviewScript, `erreurBox.textContent = trace || "— vide —"`) {
		t.Errorf("la trace Erreur doit être injectée en textContent (jamais innerHTML)")
	}
}

// TestFormsExposeFieldMessage : les formulaires exposent l'emplacement de
// message de validation sous chaque champ (data-field-message-for).
func TestFormsExposeFieldMessage(t *testing.T) {
	page := renderedPage(t, PageKBCreate("/kb/new"))
	for _, field := range []string{"id", "erreur", "notes", "resolution", "tags"} {
		if !strings.Contains(page, `data-field-message-for="field-`+field+`"`) {
			t.Errorf("champ %q sans emplacement .field-message", field)
		}
	}
	journal := renderedPage(t, PageJournalCreateWith("/journal/new", FormulaireJournal{}))
	for _, field := range []string{"date", "content"} {
		if !strings.Contains(journal, `data-field-message-for="field-`+field+`"`) {
			t.Errorf("champ journal %q sans emplacement .field-message", field)
		}
	}
}

// TestLayoutToastRegionAndActions : le layout rend la région des toasts
// accessible et le script global délègue copie (code, T-code, erreur, lien),
// confirmation en ligne et synchronisation des messages de champ.
func TestLayoutToastRegionAndActions(t *testing.T) {
	page := renderedPage(t, PageKBCreate("/kb/new"))

	for _, want := range []string{
		`id="grz-toasts"`,
		`role="status"`,
		`aria-live="polite"`,
		"window.grzToast = function",
		`getElementById("grz-toasts")`,
		"[data-copy-pre]",
		"[data-tcode]",
		"[data-copy-link]",
		"[data-delete-trigger]",
		"[data-delete-cancel]",
		"data-field-message-for",
		"field-message",
		"Copié",
	} {
		if !strings.Contains(page, want) {
			t.Errorf("layout sans %q", want)
		}
	}
	if strings.Contains(page, "window.confirm") {
		t.Errorf("le layout utilise encore window.confirm")
	}
}

// TestPanelInteractiveMarkers : le fragment du tiroir porte les marqueurs
// d'interaction (data-kb-id/module pour l'en-tête fixe, T-codes cliquables,
// Copier le lien, Erreur copiable, suppression confirmée en ligne).
func TestPanelInteractiveMarkers(t *testing.T) {
	html := renderedPage(t, PageKBDetailPanel(sampleDetail(t, "attendre la facture puis relancer /nVA01")))

	for _, want := range []string{
		`data-kb-id="KB06644754"`,
		`data-kb-module="SAP MM"`,
		`data-tcode="ME22N"`,
		`class="tcode-chip"`,
		`data-copy-link="KB06644754"`,
		`Copier le lien`,
		`data-copy-pre="1"`,
		`data-delete-trigger="1"`,
		`data-delete-confirm="1"`,
		`data-delete-cancel="1"`,
		`Erreur / Symptôme`,
		`Notes &amp; cause racine`,
		`Fiches liées`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("fragment du tiroir sans %q", want)
		}
	}
	if strings.Contains(html, "window.confirm") || strings.Contains(html, "onsubmit") {
		t.Errorf("dialogue navigateur encore présent dans le fragment")
	}
}

// TestDetailPageInteractiveMarkers : la page détail porte les mêmes actions
// (Copier le lien, Erreur copiable, suppression en ligne).
func TestDetailPageInteractiveMarkers(t *testing.T) {
	k := sampleKB(t, "KB06644754", "mm", true)
	html := renderedPage(t, PageKBDetail("/kb/detail", dto.KBDetail{KB: k, KnownIDs: []string{k.ID}}))

	for _, want := range []string{
		`data-copy-link="KB06644754"`,
		`data-copy-pre="1"`,
		`data-delete-trigger="1"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page détail sans %q", want)
		}
	}
	if strings.Contains(html, "window.confirm") || strings.Contains(html, "onsubmit") {
		t.Errorf("dialogue navigateur encore présent dans la page détail")
	}
}

// TestMarkdownCodeBlockLanguageLabel : un bloc fenced avec langage affiche
// son étiquette .md-code-lang ; sans langage, aucune étiquette.
func TestMarkdownCodeBlockLanguageLabel(t *testing.T) {
	withLang := markdownDetailHTML(t, "e", "```go\nfmt.Println(1)\n```", "")
	if !strings.Contains(withLang, `class="md-code-lang">go</span>`) {
		t.Errorf("bloc fenced go sans étiquette de langage:\n%s", withLang)
	}
	withoutLang := markdownDetailHTML(t, "e", "```\nplain\n```", "")
	if strings.Contains(withoutLang, `<span class="md-code-lang"`) {
		t.Errorf("bloc sans langage avec étiquette de langage:\n%s", withoutLang)
	}
}

// TestLocalScriptParityWithServerPanel : le clone local de la fiche porte
// les marqueurs du fragment serveur (T-codes cliquables, Erreur copiable,
// Fiches liées, Copier le lien, suppression confirmée en ligne) et plus
// aucun dialogue navigateur.
func TestLocalScriptParityWithServerPanel(t *testing.T) {
	for _, want := range []string{
		"tcode-chip",
		"data-tcode",
		"Fiches liées",
		"Références liées",
		"Aucune fiche liée",
		"addLocalErrorSection",
		"Erreur / Symptôme",
		"Notes & cause racine",
		"data-copy-link",
		"data-copy-url",
		"delete-confirm",
		"data-kb-id",
		"kb-drawer-id",
		"kb-drawer-module",
		"grzToast",
	} {
		if !strings.Contains(localKBScript, want) {
			t.Errorf("script local sans %q", want)
		}
	}
	if strings.Contains(localKBScript, "window.confirm") {
		t.Errorf("le script local utilise encore window.confirm")
	}
}

// TestJournalFinitions : en-tête avec action Nouvelle entrée, carte
// Aujourd'hui étiquetée, dates en <time> tabular-nums et suppression
// confirmée en ligne sans dialogue navigateur.
func TestJournalFinitions(t *testing.T) {
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{
		Today:       "2026-11-04",
		Entries:     []domainjournal.Day{mustDay(t, "2026-11-02", "note")},
		TodayExists: true,
	}))

	for _, want := range []string{
		`href="/journal/new"`,
		"Nouvelle entrée",
		"Aujourd&#39;hui",
		`datetime="2026-11-04"`,
		`datetime="2026-11-02"`,
		"tabular-nums",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page journal sans %q", want)
		}
	}

	entry := renderedPage(t, PageJournalEntry("/journal/2026-11-02", dto.JournalEntryPage{
		Entry: mustDay(t, "2026-11-02", "note"),
	}))
	for _, want := range []string{
		`datetime="2026-11-02"`,
		`data-delete-trigger="1"`,
		`data-delete-confirm="1"`,
		`data-delete-cancel="1"`,
	} {
		if !strings.Contains(entry, want) {
			t.Errorf("fiche journal sans %q", want)
		}
	}
	if strings.Contains(entry, "window.confirm") || strings.Contains(entry, "onsubmit") {
		t.Errorf("fiche journal avec dialogue navigateur")
	}
}

// TestKBGraphLegendAndEmptyState : le graphe vidé propose un CTA de
// création ; sa légende expose la clé visuelle (KB, tag partagé, lien).
func TestKBGraphLegendAndEmptyState(t *testing.T) {
	empty := renderedPage(t, PageKBGraph("/kb/graph", nil))
	for _, want := range []string{"Créer une KB", "Retour à l&#39;accueil"} {
		if !strings.Contains(empty, want) {
			t.Errorf("état vide du graphe sans %q", want)
		}
	}

	k := sampleKB(t, "KB06644754", "mm", true)
	full := renderedPage(t, PageKBGraph("/kb/graph", []kb.KB{k}))
	for _, want := range []string{"tag partagé", "lien explicite", "kg-edge", "kg-dot"} {
		if !strings.Contains(full, want) {
			t.Errorf("graphe sans %q", want)
		}
	}
}

// TestNordSelectFullWidthOverride : les formulaires de recherche utilisent
// .nord-input.nord-select.w-full ; la feuille inline doit rétablir 100 % de
// largeur sans casser le width:auto des sélecteurs compacts.
func TestNordSelectFullWidthOverride(t *testing.T) {
	html := renderedPage(t, layout("T", "/", nil))

	full := cssRuleBody(t, html, ".nord-input.nord-select.w-full")
	if !strings.Contains(full, "width: 100%") {
		t.Errorf("%s sans width: 100%% :\n%s", ".nord-input.nord-select.w-full", full)
	}

	compact := cssRuleBody(t, html, ".nord-input.nord-select {")
	if !strings.Contains(compact, "width: auto") {
		t.Errorf("règle compacte .nord-input.nord-select modifiée :\n%s", compact)
	}

	search := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		KnownTags: []string{"mm"},
	}))
	if !strings.Contains(search, `class="nord-input nord-select w-full text-sm"`) {
		t.Errorf("le sélecteur Tag de /kb/search ne porte plus nord-select + w-full:\n%s", search)
	}
}

// TestSearchInputHidesWebKitCancelButton : le champ type=search ne doit pas
// afficher le bouton d'effacement natif WebKit en plus du « × » custom.
func TestSearchInputHidesWebKitCancelButton(t *testing.T) {
	html := renderedPage(t, layout("T", "/", nil))
	rule := cssRuleBody(t, html, ".nord-search::-webkit-search-cancel-button")
	for _, want := range []string{
		"::-webkit-search-decoration",
		"-webkit-appearance: none",
		"display: none",
	} {
		if !strings.Contains(rule, want) {
			t.Errorf("règle de masquage du bouton natif sans %q :\n%s", want, rule)
		}
	}
}
