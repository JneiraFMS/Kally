package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
)

func searchHit(date string, item domainjournal.Item) domainjournal.Hit {
	return domainjournal.Hit{Date: date, Item: item}
}

// TestPageJournalSearchFormEmpty : formulaire GET /journal/search avec champ
// texte, filtres type et KB (options connues), bouton Rechercher ; journal
// vide → état vide sans lien Réinitialiser.
func TestPageJournalSearchFormEmpty(t *testing.T) {
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		KnownIDs: []string{"KB-0001", "KB-0002"},
	}))

	for _, want := range []string{
		`action="/journal/search"`,
		`method="get"`,
		`name="q"`,
		`name="kind"`,
		"Tous les types",
		"Résolu",
		"À suivre",
		`name="kb"`,
		"Toutes les KB",
		`value="KB-0001"`,
		"Rechercher",
		"Le journal est vide",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche journal vide sans %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "Réinitialiser") {
		t.Errorf("critère vide ne doit pas proposer Réinitialiser")
	}
}

// TestPageJournalSearchResults : critères réaffichés (sélections
// comprises), compteur, résultats avec date cliquable, badge, KB liée,
// terme surligné et lien de réinitialisation.
func TestPageJournalSearchResults(t *testing.T) {
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: "applique", Kind: domainjournal.KindResolved, KB: "KB-0001"},
		Hits: []domainjournal.Hit{searchHit("2026-11-03", domainjournal.Item{
			Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001",
			Content: "Correctif appliqué pour l'article",
		})},
		KnownIDs: []string{"KB-0001"},
	}))

	for _, want := range []string{
		`value="applique"`,
		`value="resolu" selected`,
		`value="KB-0001" selected`,
		`href="/journal/2026-11-03"`,
		`datetime="2026-11-03"`,
		`datetime="09:30"`,
		"Résolu",
		`href="/kb/detail?id=KB-0001"`,
		"1 résultat",
		`<mark class="journal-mark">appliqué</mark>`,
		"Réinitialiser",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("résultat de recherche sans %q:\n%s", want, html)
		}
	}
}

// TestPageJournalSearchHighlight : surlignage insensible casse/accents des
// termes multiples, et fenêtre d'extrait centrée sur une correspondance
// lointaine avec ellipses.
func TestPageJournalSearchHighlight(t *testing.T) {
	long := strings.Repeat("contexte sans intérêt ", 30) + "le correctif RÉSOLU est vérifié"
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: "resolu verifie"},
		Hits: []domainjournal.Hit{searchHit("2026-11-03", domainjournal.Item{
			Kind: domainjournal.KindNote, Content: long,
		})},
	}))

	if strings.Count(html, `class="journal-mark"`) != 2 {
		t.Errorf("attendu 2 termes surlignés:\n%s", html)
	}
	for _, want := range []string{
		`<mark class="journal-mark">RÉSOLU</mark>`,
		`<mark class="journal-mark">vérifié</mark>`,
		"… ",
		"1 résultat",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("surlignage/extrait sans %q:\n%s", want, html)
		}
	}
}

// TestPageJournalSearchNoResults : recherche active sans résultat → message
// dédié et lien pour effacer les critères.
func TestPageJournalSearchNoResults(t *testing.T) {
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: "introuvable"},
	}))
	for _, want := range []string{
		"Aucune entrée ne correspond à cette recherche",
		`href="/journal/search"`,
		"Effacer les critères",
		`value="introuvable"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche sans résultat sans %q:\n%s", want, html)
		}
	}
}

// TestPageJournalSearchEscapesInput : le contenu et la requête ne peuvent
// jamais injecter de HTML brut.
func TestPageJournalSearchEscapesInput(t *testing.T) {
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{Query: `<img src=x onerror=alert(1)>`},
		Hits: []domainjournal.Hit{searchHit("2026-11-03", domainjournal.Item{
			Kind: domainjournal.KindNote, Content: `<script>alert(1)</script> ${1+1}`,
		})},
	}))
	if strings.Contains(html, "<script>alert(1)</script>") || strings.Contains(html, `<img src=x`) {
		t.Errorf("la recherche injecte du HTML brut:\n%s", html)
	}
	if !strings.Contains(html, "&lt;img src=x") {
		t.Errorf("la requête n'est pas échappée dans l'attribut value")
	}
}

// TestPageJournalSearchChoices : la KB sélectionnée hors liste connue reste
// affichée sélectionnée pour ne pas perdre le filtre.
func TestPageJournalSearchChoices(t *testing.T) {
	html := renderedPage(t, PageJournalSearch("/journal/search", dto.JournalSearchPage{
		Criteria: dto.JournalSearchCriteria{KB: "KB-DISPARUE"},
		KnownIDs: []string{"KB-0001"},
	}))
	if !strings.Contains(html, `value="KB-DISPARUE" selected`) {
		t.Errorf("KB sélectionnée hors liste perdue:\n%s", html)
	}
}

// TestPageJournalLinksToAdvancedSearch : la page journal propose un accès à
// la recherche plein texte dédiée.
func TestPageJournalLinksToAdvancedSearch(t *testing.T) {
	html := renderedPage(t, PageJournal("/journal", dto.JournalPage{
		Today:       "2026-11-03",
		TodayExists: true,
		Entries:     []domainjournal.Day{mustDay(t, "2026-11-02", "note")},
	}))
	if !strings.Contains(html, `href="/journal/search"`) || !strings.Contains(html, "Recherche avancée") {
		t.Errorf("page journal sans lien vers la recherche avancée:\n%s", html)
	}
}
