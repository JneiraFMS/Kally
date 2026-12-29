package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"
)

func TestPageKBSearchFormAndResults(t *testing.T) {
	hitKB := sampleKB(t, "KB-0001", "Erreur négative", "Notes", "Résolution", "mm")
	page := dto.KBSearchPage{
		Criteria:  dto.KBSearchCriteria{Query: "négative", Tag: "mm"},
		KnownTags: []string{"mm", "sap"},
		Hits:      []kb.Hit{{KB: hitKB, Field: kb.SearchFieldErreur}},
	}
	html := renderedPage(t, PageKBSearch("/kb/search", page))
	for _, want := range []string{
		`action="/kb/search"`, `method="get"`, `id="kb-search-q"`, `value="négative"`,
		`id="kb-search-tag"`, `name="tag"`, `<option value="mm" selected`, `Tous les tags`,
		`Réinitialiser`, `1 résultat`,
		`KB-0001`, `SAP MM`, `Erreur`, `<mark class="search-mark">négative</mark>`,
		`class="result-card"`, `class="result-excerpt"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche KB sans %q", want)
		}
	}
}

func TestPageKBSearchEmptyStatesAndEscaping(t *testing.T) {
	emptyDB := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{}))
	for _, want := range []string{`Aucune KB enregistrée`, `Créer une première fiche`} {
		if !strings.Contains(emptyDB, want) {
			t.Errorf("recherche vide sans %q", want)
		}
	}
	noHit := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria: dto.KBSearchCriteria{Query: `<script>alert(1)</script>`},
	}))
	if !strings.Contains(noHit, `Aucune KB ne correspond à cette recherche.`) || !strings.Contains(noHit, `Effacer les critères`) {
		t.Errorf("état sans résultat incomplet")
	}
	if strings.Contains(noHit, `<script>alert(1)</script>`) {
		t.Errorf("critère de recherche non échappé")
	}
	// Le compte de résultats s'accorde.
	hitKB := sampleKB(t, "KB-2", "e", "n", "r", "sap")
	plural := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria: dto.KBSearchCriteria{Query: "x"},
		Hits:     []kb.Hit{{KB: hitKB, Field: kb.SearchFieldNotes}, {KB: hitKB, Field: kb.SearchFieldResolution}},
	}))
	if !strings.Contains(plural, "2 résultats") {
		t.Errorf("pluriel des résultats manquant")
	}
}

func TestPageJournalSearchFormResultsAndEscaping(t *testing.T) {
	hit := domainjournal.Hit{
		Date: "2026-11-02",
		Item: domainjournal.Item{Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "Ticket résolu"},
	}
	page := dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: "résolu", Kind: domainjournal.KindResolved, KB: "KB-0001"},
		KnownIDs: []string{"KB-0001", "KB-0002"},
		Hits:     []domainjournal.Hit{hit},
	}
	html := renderedPage(t, PageJournalSearch("/journal/search", page))
	for _, want := range []string{
		`action="/journal/search"`, `method="get"`, `id="journal-search-q"`, `value="résolu"`,
		`id="journal-search-kind"`, `id="journal-search-kb"`, `<option value="resolu" selected`,
		`<option value="KB-0001" selected`, `Résolu`, `2 novembre 2026`, `09:30`, `KB-0001`,
		`<mark class="search-mark">résolu</mark>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche journal sans %q", want)
		}
	}
	noHit := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: "<script>x</script>"},
	}))
	if strings.Contains(noHit, "<script>x</script>") {
		t.Errorf("critère journal non échappé")
	}
	for _, want := range []string{`Aucune entrée ne correspond à cette recherche.`, `Effacer les critères`} {
		if !strings.Contains(noHit, want) {
			t.Errorf("état vide recherche journal sans %q", want)
		}
	}
	empty := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{}))
	for _, want := range []string{`Le journal est vide`, `Créer la première entrée`} {
		if !strings.Contains(empty, want) {
			t.Errorf("journal vide sans %q", want)
		}
	}
}

func TestPageAccueilLinksToAdvancedSearch(t *testing.T) {
	k := sampleKB(t, "KB-1", "e", "n", "r", "sap")
	html := renderedPage(t, PageAccueil("/", []kb.KB{k}))
	if !strings.Contains(html, `href="/kb/search"`) || !strings.Contains(html, "Recherche avancée") {
		t.Errorf("lien Recherche avancée absent de l'accueil")
	}
}
