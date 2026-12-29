package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
)

func TestPageJournalComposerEnriched(t *testing.T) {
	page := dto.JournalPage{
		Today:       "2026-11-04",
		TodayExists: false,
		KnownIDs:    []string{"KB-0001", "KB-0002"},
	}
	html := renderedPage(t, PageJournal("/journal", page))
	for _, want := range []string{
		`class="journal-composer"`, `data-journal-composer="1"`,
		`data-journal-kind="note"`, `data-journal-kind="resolu"`, `data-journal-kind="a_suivre"`,
		`aria-pressed="true"`, `data-journal-kind-input="1"`, `name="kind"`,
		`name="content"`, `data-image-paste`, `placeholder="Ajouter une note`,
		`data-kb-multiselect="1"`, `data-kb-toggle="1"`, `aria-expanded="false"`,
		`id="composer-kb-panel"`, `data-kb-search="1"`,
		`type="checkbox" name="kb" value="KB-0001"`, `type="checkbox" name="kb" value="KB-0002"`,
		`Aucune KB liée`, `Ajouter`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("composeur journal sans %q", want)
		}
	}
	if strings.Contains(html, `<select name="kb"`) {
		t.Errorf("l'ancien <select> unique de KB liée doit être remplacé par le sélecteur multi-KB")
	}
}

func TestPageJournalHistoryTimeline(t *testing.T) {
	entries := []domainjournal.Day{
		mustDay(t, "2026-11-03", "resolu", "Ticket résolu"),
		mustDay(t, "2026-11-02", "note", "Observation"),
	}
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{
		Today:    "2026-11-04",
		Entries:  entries,
		KnownIDs: []string{"KB-0001"},
	}))
	for _, want := range []string{
		`id="journal-filter"`, `data-journal-filter="1"`,
		`data-journal-kind-filter=""`, `data-journal-kind-filter="note"`, `data-journal-kind-filter="resolu"`, `data-journal-kind-filter="a_suivre"`,
		`id="journal-count"`, `id="journal-timeline"`,
		`data-journal-day="1"`, `data-journal-item="1"`, `data-journal-kind="resolu"`, `data-journal-kind="note"`,
		`3 novembre 2026`, `2 novembre 2026`, `datetime="2026-11-03"`,
		`data-delete-trigger="1"`, `data-delete-confirm="1"`, `data-delete-cancel="1"`,
		`data-journal-filter-clear="1"`, `id="journal-no-results"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("journal sans %q", want)
		}
	}
	// data-search alimente le filtrage historique côté client.
	if !strings.Contains(html, `data-search="2026-11-03 3 novembre 2026`) {
		t.Errorf("clé de recherche de jour manquante")
	}
	noNestedAnchors(t, html)
}

func TestPageJournalEmptyState(t *testing.T) {
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{Today: "2026-11-04"}))
	for _, want := range []string{`id="journal-empty"`, `Pas encore d&#39;entrée.`} {
		if !strings.Contains(html, want) {
			t.Errorf("état vide journal sans %q", want)
		}
	}
	if strings.Contains(html, `id="journal-timeline"`) {
		t.Errorf("timeline rendue sans aucune entrée")
	}
}

func TestPageJournalComposerErrorPreservesDraft(t *testing.T) {
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{
		Today:         "2026-11-04",
		ComposerError: "Données invalides : contenu de la note vide.",
		Draft: dto.JournalComposerDraft{
			Content: "Brouillon conservé",
			Kind:    domainjournal.KindTodo,
			KBLink:  "KB-0001",
		},
		KnownIDs: []string{"KB-0001", "KB-0002"},
	}))
	for _, want := range []string{
		`role="alert"`, `Données invalides : contenu de la note vide.`,
		`Brouillon conservé`, `data-journal-kind="a_suivre"`, `aria-pressed="true"`,
		`value="KB-0001"` + ` checked`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("composeur en erreur sans %q", want)
		}
	}
}

func TestPageJournalEntryDetailAndNavigation(t *testing.T) {
	day := mustDay(t, "2026-11-02", "note", "Note legacy")
	page := dto.JournalEntryPage{Entry: day, Prev: "2026-11-01", Next: "2026-11-03"}
	html := renderedPage(t, PageJournalEntry("/journal/2026-11-02", page))
	for _, want := range []string{
		`2 novembre 2026`, `datetime="2026-11-02"`, `Modifier`,
		`/journal/2026-11-02/edit`, `data-delete-trigger="1"`, `data-delete-confirm="1"`, `data-delete-cancel="1"`,
		`/journal/2026-11-01`, `Jour précédent`, `/journal/2026-11-03`, `Jour suivant`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("fiche journal sans %q", want)
		}
	}

	last := renderedPage(t, PageJournalEntry("/journal/2026-11-02", dto.JournalEntryPage{Entry: day}))
	if !strings.Contains(last, `class="nav-placeholder"`) {
		t.Errorf("navigation extrême sans placeholder aligné")
	}
	noNestedAnchors(t, html)
}

func TestJournalEditForms(t *testing.T) {
	legacy := renderedPage(t, PageJournalEdit("/journal/2026-11-02/edit", mustDay(t, "2026-11-02", "note", "Contenu")))
	for _, want := range []string{`Journal du 2 novembre 2026`, `value="2026-11-02"`, `readonly`, `Contenu`, `action="/journal/edit"`} {
		if !strings.Contains(legacy, want) {
			t.Errorf("édition legacy sans %q", want)
		}
	}

	structured := mustDay(t, "2026-11-03", "resolu", "Résolu un")
	html := renderedPage(t, PageJournalEditStructuredWith("/journal/2026-11-03/edit", "2026-11-03", 1,
		FormulaireJournal{Valeurs: map[string]string{"item_0_time": "09:30", "item_0_kind": "resolu", "item_0_kb": "KB-0001", "item_0_content": "Résolu un"}},
		"KB-0001", "KB-0002"))
	_ = structured
	for _, want := range []string{
		`name="structured" value="1"`, `name="item_count" value="1"`,
		`name="item_0_time"`, `value="09:30"`, `name="item_0_kind"`, `<option value="resolu" selected`,
		`name="item_0_kb"`, `<option value="KB-0001" selected`, `name="item_0_content"`, `Résolu un`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("édition structurée sans %q", want)
		}
	}
}

func TestJournalScriptContract(t *testing.T) {
	js := readAsset(t, "journal.js")
	for _, want := range []string{
		"data-journal-composer", "data-journal-kind", "data-journal-kind-input",
		"data-kb-multiselect", "data-kb-toggle", "data-kb-search", "data-kb-option",
		"data-journal-kind-filter", "data-journal-day", "data-journal-item",
		"data-journal-filter", "journal-count", "journal-no-results", "[[",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("journal.js sans %q", want)
		}
	}
}

func TestFormatDateFR(t *testing.T) {
	cases := map[string]string{
		"2026-11-03": "3 novembre 2026",
		"2026-01-01": "1 janvier 2026",
		"invalide":   "invalide",
		"2026-13-01": "2026-13-01",
	}
	for input, want := range cases {
		if got := formatDateFR(input); got != want {
			t.Errorf("formatDateFR(%q) = %q, want %q", input, got, want)
		}
	}
}
