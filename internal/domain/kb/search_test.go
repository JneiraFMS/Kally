package kb

import (
	"slices"
	"testing"
)

func mustSearchKB(t *testing.T, id, erreur, notes, resolution string, tags ...string) KB {
	t.Helper()
	k, err := NewKB(id, erreur, notes, resolution, tags...)
	if err != nil {
		t.Fatalf("NewKB(%s): %v", id, err)
	}
	return k
}

// TestSearchFindsAcrossFieldsAndFoldsAccents : la recherche couvre ID, tags,
// Erreur, Notes et Résolution, ignore casse/accents et choisit le champ
// d'extrait par priorité Notes > Résolution > Erreur > Tags > ID.
func TestSearchFindsAcrossFieldsAndFoldsAccents(t *testing.T) {
	kbs := []KB{
		mustSearchKB(t, "KB-0001", "Échec facture", "diagnostic", "corriger", "mm", "incident"),
		mustSearchKB(t, "KB-0002", "Autre", "Le stock négatif", "ME22N", "sd"),
		mustSearchKB(t, "KB-0003", "Rien", "texte", "autre", "kpi"),
	}

	tests := []struct {
		name  string
		query string
		ids   []string
		field SearchField
	}{
		{"accent et casse dans Erreur", "FACTURE", []string{"KB-0001"}, SearchFieldErreur},
		{"accent replié dans Notes", "negatif", []string{"KB-0002"}, SearchFieldNotes},
		{"T-code dans Résolution", "me22n", []string{"KB-0002"}, SearchFieldResolution},
		{"multi-termes dans Notes", "stock negatif", []string{"KB-0002"}, SearchFieldNotes},
		{"ID", "kb-0003", []string{"KB-0003"}, SearchFieldID},
		{"tag seul", "incident", []string{"KB-0001"}, SearchFieldTags},
		{"termes répartis entre champs", "stock me22n", []string{"KB-0002"}, SearchFieldNotes},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hits := Search(kbs, SearchCriteria{Query: tt.query})
			gotIDs := make([]string, 0, len(hits))
			for _, hit := range hits {
				gotIDs = append(gotIDs, hit.KB.ID)
			}
			if !slices.Equal(gotIDs, tt.ids) {
				t.Fatalf("Search(%q) IDs = %v, want %v", tt.query, gotIDs, tt.ids)
			}
			if len(hits) > 0 && hits[0].Field != tt.field {
				t.Errorf("Search(%q) Field = %q, want %q", tt.query, hits[0].Field, tt.field)
			}
		})
	}
}

// TestSearchRequiresAllTerms : tous les termes sont requis (ET), même s'ils
// peuvent provenir de champs différents d'une même KB.
func TestSearchRequiresAllTerms(t *testing.T) {
	kbs := []KB{
		mustSearchKB(t, "KB-0001", "Échec facture", "diagnostic", "corriger", "mm"),
		mustSearchKB(t, "KB-0002", "Autre", "Le stock négatif", "ME22N", "sd"),
	}
	if hits := Search(kbs, SearchCriteria{Query: "diagnostic stock"}); len(hits) != 0 {
		t.Errorf("termes incompatibles = %+v, want vide", hits)
	}
	if hits := Search(kbs, SearchCriteria{Query: "echec diagnostic mm"}); len(hits) != 1 || hits[0].KB.ID != "KB-0001" {
		t.Errorf("termes répartis dans la même KB = %+v, want KB-0001", hits)
	}
}

// TestSearchFiltersByTag : le filtre tag s'applique en plus de la requête.
func TestSearchFiltersByTag(t *testing.T) {
	kbs := []KB{
		mustSearchKB(t, "KB-0001", "e", "n", "r", "mm", "incident"),
		mustSearchKB(t, "KB-0002", "e", "n", "r", "sd"),
	}
	if hits := Search(kbs, SearchCriteria{Tag: "mm"}); len(hits) != 1 || hits[0].KB.ID != "KB-0001" {
		t.Errorf("Search(tag=mm) = %+v, want KB-0001", hits)
	}
	if hits := Search(kbs, SearchCriteria{Query: "e", Tag: "sd"}); len(hits) != 1 {
		t.Errorf("Search(q=e, tag=sd) = %+v, want KB-0002", hits)
	}
	if hits := Search(kbs, SearchCriteria{Query: "e", Tag: "inconnu"}); len(hits) != 0 {
		t.Errorf("Search(tag inconnu) = %+v, want vide", hits)
	}
}

// TestSearchEmptyQueryReturnsAll : sans requête, toutes les KB (filtrées par
// tag) sont retournées dans l'ordre d'entrée, sans champ d'extrait.
func TestSearchEmptyQueryReturnsAll(t *testing.T) {
	kbs := []KB{
		mustSearchKB(t, "KB-0002", "", "n", "r", "sd"),
		mustSearchKB(t, "KB-0001", "", "n", "r", "mm"),
	}
	hits := Search(kbs, SearchCriteria{Query: "   "})
	if len(hits) != 2 || hits[0].KB.ID != "KB-0002" || hits[1].KB.ID != "KB-0001" {
		t.Fatalf("Search(vide) = %+v, want ordre d'entrée", hits)
	}
	if hits[0].Field != "" || hits[1].Field != "" {
		t.Errorf("Search(vide) Field = %q/%q, want vide", hits[0].Field, hits[1].Field)
	}
	tagged := Search(kbs, SearchCriteria{Tag: "mm"})
	if len(tagged) != 1 || tagged[0].KB.ID != "KB-0001" {
		t.Errorf("Search(vide, tag=mm) = %+v, want KB-0001", tagged)
	}
}

// TestAllTagsSortedUnique : tous les tags distincts des KB, triés.
func TestAllTagsSortedUnique(t *testing.T) {
	kbs := []KB{
		mustSearchKB(t, "KB-1", "", "", "", "sd", "mm"),
		mustSearchKB(t, "KB-2", "", "", "", "mm", "kpi"),
	}
	if got := AllTags(kbs); !slices.Equal(got, []string{"kpi", "mm", "sd"}) {
		t.Errorf("AllTags() = %v, want [kpi mm sd]", got)
	}
}
