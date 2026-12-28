package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	kb "grz/internal/domain/kb"
)

func searchKB(t *testing.T, id, erreur, notes, resolution string, tags ...string) kb.KB {
	t.Helper()
	k, err := kb.NewKB(id, erreur, notes, resolution, tags...)
	if err != nil {
		t.Fatalf("NewKB(%s): %v", id, err)
	}
	return k
}

// TestPageKBSearchFormEmpty : formulaire GET /kb/search avec champ texte,
// filtre tag (options connues), bouton Rechercher ; base vide → état vide
// sans lien Réinitialiser.
func TestPageKBSearchFormEmpty(t *testing.T) {
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		KnownTags: []string{"incident", "mm"},
	}))

	for _, want := range []string{
		`action="/kb/search"`,
		`method="get"`,
		`name="q"`,
		`name="tag"`,
		"Tous les tags",
		`value="incident"`,
		`value="mm"`,
		"Rechercher",
		"Aucune KB enregistrée",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche KB vide sans %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "Réinitialiser") {
		t.Errorf("critère vide ne doit pas proposer Réinitialiser")
	}
}

// TestPageKBSearchResults : critères réaffichés (sélections comprises),
// compteur, résultat avec ID cliquable, module, extrait de la section
// surligné et lien de réinitialisation.
func TestPageKBSearchResults(t *testing.T) {
	k := searchKB(t, "KB-0001", "Échec Facture", "diagnostic", "Corriger avec ME22N", "incident", "mm")
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria:  dto.KBSearchCriteria{Query: "facture", Tag: "mm"},
		Hits:      []kb.Hit{{KB: k, Field: kb.SearchFieldErreur}},
		KnownTags: []string{"incident", "mm"},
	}))

	for _, want := range []string{
		`value="facture"`,
		`value="mm" selected`,
		`href="/kb/detail?id=KB-0001"`,
		"SAP MM",
		"1 résultat",
		"Erreur",
		`<mark class="search-mark">Facture</mark>`,
		"Réinitialiser",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("résultat de recherche KB sans %q:\n%s", want, html)
		}
	}
}

// TestPageKBSearchHighlight : surlignage insensible casse/accents des termes
// multiples et fenêtre d'extrait centrée sur une correspondance lointaine.
func TestPageKBSearchHighlight(t *testing.T) {
	long := strings.Repeat("contexte sans intérêt ", 30) + "le correctif RÉSOLU est vérifié"
	k := searchKB(t, "KB-0001", "e", long, "r", "mm")
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria: dto.KBSearchCriteria{Query: "resolu verifie"},
		Hits:     []kb.Hit{{KB: k, Field: kb.SearchFieldNotes}},
	}))

	if strings.Count(html, `class="search-mark"`) != 2 {
		t.Errorf("attendu 2 termes surlignés:\n%s", html)
	}
	for _, want := range []string{
		`<mark class="search-mark">RÉSOLU</mark>`,
		`<mark class="search-mark">vérifié</mark>`,
		"… ",
		"1 résultat",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("surlignage/extrait KB sans %q:\n%s", want, html)
		}
	}
}

// TestPageKBSearchNoResults : recherche active sans résultat → message
// dédié et lien pour effacer les critères.
func TestPageKBSearchNoResults(t *testing.T) {
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria: dto.KBSearchCriteria{Query: "introuvable"},
	}))
	for _, want := range []string{
		"Aucune KB ne correspond à cette recherche",
		`href="/kb/search"`,
		"Effacer les critères",
		`value="introuvable"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("recherche KB sans résultat sans %q:\n%s", want, html)
		}
	}
}

// TestPageKBSearchChoices : le tag sélectionné hors liste connue reste
// affiché sélectionné pour ne pas perdre le filtre.
func TestPageKBSearchChoices(t *testing.T) {
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria:  dto.KBSearchCriteria{Tag: "disparu"},
		KnownTags: []string{"mm"},
	}))
	if !strings.Contains(html, `value="disparu" selected`) {
		t.Errorf("tag sélectionné hors liste perdu:\n%s", html)
	}
}

// TestPageAccueilLinksToAdvancedSearch : l'accueil propose un accès à la
// recherche plein texte dédiée à côté de la recherche fuzzy.
func TestPageAccueilLinksToAdvancedSearch(t *testing.T) {
	html := renderedPage(t, PageAccueil("/", []kb.KB{mustCardKB(t, "KB-0001", "mm")}))
	if !strings.Contains(html, `href="/kb/search"`) || !strings.Contains(html, "Recherche avancée") {
		t.Errorf("accueil sans lien vers la recherche avancée:\n%s", html)
	}
}

// TestPageKBSearchEscapesInput : le contenu et la requête ne peuvent jamais
// injecter de HTML brut.
func TestPageKBSearchEscapesInput(t *testing.T) {
	k := searchKB(t, "KB-0001", `<script>alert(1)</script>`, "n", "r", "mm")
	html := renderedPage(t, PageKBSearch("/kb/search", dto.KBSearchPage{
		Criteria: dto.KBSearchCriteria{Query: `<img src=x onerror=alert(1)>`},
		Hits:     []kb.Hit{{KB: k, Field: kb.SearchFieldErreur}},
	}))
	if strings.Contains(html, "<script>alert(1)</script>") || strings.Contains(html, `<img src=x`) {
		t.Errorf("la recherche KB injecte du HTML brut:\n%s", html)
	}
	if !strings.Contains(html, "&lt;img src=x") {
		t.Errorf("la requête n'est pas échappée dans l'attribut value")
	}
}
