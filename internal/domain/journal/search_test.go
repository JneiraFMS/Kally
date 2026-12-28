package journal

import (
	"reflect"
	"testing"
)

// TestSearch : recherche plein texte multi-termes (ET) insensible aux
// accents, sur le contenu et les métadonnées (date, heure, type, KB liée),
// avec filtres type et KB, jours du plus récent au plus ancien.
func TestSearch(t *testing.T) {
	days := []Day{
		{Date: "2026-11-01", Items: []Item{
			{Kind: KindNote, Content: "Correctif appliqué pour l'article SAP"},
		}},
		{Date: "2026-11-03", Items: []Item{
			{Time: "09:30", Kind: KindResolved, KBLink: "KB-0001", Content: "Le diagnostic est résolu"},
			{Time: "14:05", Kind: KindTodo, Content: "Relancer le fournisseur demain"},
		}},
		{Date: "2026-11-02", Items: []Item{
			{Kind: KindNote, Content: "note quelconque sans rapport"},
		}},
	}

	// Requête simple insensible aux accents : trouve la note du 1er.
	hits := Search(days, SearchCriteria{Query: "APPLIQUE"})
	if len(hits) != 1 || hits[0].Date != "2026-11-01" {
		t.Fatalf("Search(applique) = %+v, want 1 hit le 2026-11-01", hits)
	}

	// Multi-termes : tous les termes sont requis.
	hits = Search(days, SearchCriteria{Query: "fournisseur relancer"})
	if len(hits) != 1 || hits[0].Date != "2026-11-03" || hits[0].Item.Kind != KindTodo {
		t.Fatalf("Search(fournisseur relancer) = %+v", hits)
	}
	if hits := Search(days, SearchCriteria{Query: "fournisseur diagnostic"}); len(hits) != 0 {
		t.Errorf("Search(termes incompatibles) = %+v, want vide", hits)
	}

	// Les métadonnées participent à la recherche : KB liée, type, date.
	hits = Search(days, SearchCriteria{Query: "kb-0001"})
	if len(hits) != 1 || hits[0].Item.Kind != KindResolved {
		t.Errorf("Search(kb-0001) = %+v, want l'entrée liée", hits)
	}
	hits = Search(days, SearchCriteria{Query: "a suivre"})
	if len(hits) != 1 || hits[0].Date != "2026-11-03" || hits[0].Item.Kind != KindTodo {
		t.Errorf("Search(a suivre) = %+v, want l'entrée à suivre", hits)
	}

	// Filtres type et KB.
	if hits := Search(days, SearchCriteria{Kind: KindResolved}); len(hits) != 1 || hits[0].Item.Kind != KindResolved {
		t.Errorf("Search(kind=resolu) = %+v", hits)
	}
	if hits := Search(days, SearchCriteria{KB: "KB-0001"}); len(hits) != 1 || hits[0].Date != "2026-11-03" {
		t.Errorf("Search(kb=KB-0001) = %+v", hits)
	}
	if hits := Search(days, SearchCriteria{Query: "sans rapport", Kind: KindTodo}); len(hits) != 0 {
		t.Errorf("Search(requête + mauvais type) = %+v, want vide", hits)
	}

	// Sans critère : tout le journal, jours du plus récent au plus ancien et
	// entrées dans l'ordre du jour.
	all := Search(days, SearchCriteria{})
	wantDates := []string{"2026-11-03", "2026-11-03", "2026-11-02", "2026-11-01"}
	if len(all) != len(wantDates) {
		t.Fatalf("Search(vide) = %+v, want %d hits", all, len(wantDates))
	}
	gotDates := make([]string, 0, len(all))
	for _, h := range all {
		gotDates = append(gotDates, h.Date)
	}
	if !reflect.DeepEqual(gotDates, wantDates) {
		t.Errorf("Search(vide) dates = %v, want %v", gotDates, wantDates)
	}
	if all[0].Item.Time != "09:30" || all[1].Item.Time != "14:05" {
		t.Errorf("Search(vide) ordre des entrées = %+v", all[:2])
	}
}
