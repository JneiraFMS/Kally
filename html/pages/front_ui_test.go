package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"
)

func TestGlobalUiContractInAssets(t *testing.T) {
	appJS := readAsset(t, "app.js")
	for _, want := range []string{
		"window.grzToast", "aria-live", "role", "navigator.clipboard", "execCommand",
		"[data-delete-trigger]", "[data-delete-cancel]", "[data-copy-target]",
		"[data-copy-wikilink]", "[data-tcode]", "[data-copy-link]", ".md-code-copy",
		"[data-copy-code]", "data-field-message-for", "field-error",
		"metaKey", "ctrlKey", "ArrowDown", "ArrowUp", "Escape", "Enter",
		"data-theme-toggle", "localStorage", "grz-theme",
		"data-open-palette", "data-sidebar-toggle", "kb-drawer",
		"data-image-paste", "/media",
	} {
		if !strings.Contains(appJS, want) {
			t.Errorf("app.js sans %q", want)
		}
	}
	if strings.Contains(appJS, "innerHTML = message") {
		t.Errorf("les messages toast ne doivent jamais être injectés en innerHTML")
	}
	// L'échappement des données utilisateur dans les toasts passe par textContent.
	if !strings.Contains(appJS, "el(\"span\", \"toast-text\", message)") {
		t.Errorf("toast texte doit être posé via textContent")
	}
}

func TestCopyAndDeleteMarkersAcrossPages(t *testing.T) {
	detail := sampleDetail(t, "KB06644754", "Résolution /nME22N à copier")
	panel := renderedPage(t, PageKBDetailPanel(detail))
	for _, want := range []string{
		`data-copy-target="#kb-error-text"`, `data-copy-target="#kb-resolution-text"`,
		`data-copy-wikilink="[[KB06644754]]"`, `data-tcode="`,
		`data-delete-trigger="1"`, `data-delete-confirm="1"`, `data-delete-cancel="1"`,
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("fragment lecteur sans marqueur %q", want)
		}
	}
	if strings.Contains(panel, "window.confirm") || strings.Contains(panel, "onsubmit") {
		t.Errorf("dialogue navigateur encore présent dans le lecteur")
	}
}

func TestJournalFinitions(t *testing.T) {
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{
		Today:       "2026-11-04",
		Entries:     []domainjournal.Day{mustDay(t, "2026-11-02", "note", "Une note")},
		TodayExists: true,
	}))
	for _, want := range []string{
		`href="/journal/new"`, `Nouvelle entrée`, `Aujourd&#39;hui`,
		`datetime="2026-11-04"`, `datetime="2026-11-02"`, `tabular`,
		`data-delete-trigger="1"`, `data-delete-confirm="1"`, `data-delete-cancel="1"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page journal sans %q", want)
		}
	}
	if strings.Contains(html, "window.confirm") || strings.Contains(html, "onsubmit") {
		t.Errorf("dialogue navigateur dans le journal")
	}
}

func TestGraphLegendAndEmptyState(t *testing.T) {
	empty := renderedPage(t, PageKBGraph("/kb/graph", nil))
	for _, want := range []string{"Nouvelle fiche", "Aucune KB : le graphe est vide.", "Retour aux fiches"} {
		if !strings.Contains(empty, want) {
			t.Errorf("état vide du graphe sans %q", want)
		}
	}
	k := sampleKB(t, "KB06644754", "e", "n", "r", "cc_flow")
	full := renderedPage(t, PageKBGraph("/kb/graph", []kb.KB{k}))
	for _, want := range []string{"tag partagé", "lien explicite", "kg-edge", "kg-dot", "data-graph-svg", "graph-inspector"} {
		if !strings.Contains(full, want) {
			t.Errorf("graphe sans %q", want)
		}
	}
}
