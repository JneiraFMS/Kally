package usecases

import (
	"context"
	"errors"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
)

// TestJournalServiceSearch : la recherche plein texte s'appuie sur toutes les
// entrées, filtre par type et KB liée, expose les KB connues et valide le
// type demandé.
func TestJournalServiceSearch(t *testing.T) {
	repo := newFakeJournalRepository()
	ctx := context.Background()

	legacy, err := domainjournal.NewDay("2026-11-01", []domainjournal.Item{
		{Kind: domainjournal.KindNote, Content: "Correctif appliqué pour l'article SAP"},
	})
	if err != nil {
		t.Fatalf("NewDay(): %v", err)
	}
	structured, err := domainjournal.NewDay("2026-11-03", []domainjournal.Item{
		{Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "diagnostic résolu"},
		{Time: "14:05", Kind: domainjournal.KindTodo, Content: "relancer le fournisseur"},
	})
	if err != nil {
		t.Fatalf("NewDay(): %v", err)
	}
	for _, day := range []domainjournal.Day{legacy, structured} {
		if err := repo.Save(ctx, day); err != nil {
			t.Fatalf("Save(): %v", err)
		}
	}
	svc := NewJournalService(repo, newFakeKBRepository("KB-0002", "KB-0001"))

	page, err := svc.Search(ctx, dto.JournalSearchCriteria{Query: "  APPLIQUE  "})
	if err != nil {
		t.Fatalf("Search(): %v", err)
	}
	if page.Criteria.Query != "APPLIQUE" {
		t.Errorf("Search() requête non regroomée = %q", page.Criteria.Query)
	}
	if len(page.Hits) != 1 || page.Hits[0].Date != "2026-11-01" {
		t.Errorf("Search(applique) hits = %+v", page.Hits)
	}
	if len(page.KnownIDs) != 2 || page.KnownIDs[0] != "KB-0001" || page.KnownIDs[1] != "KB-0002" {
		t.Errorf("Search() KnownIDs = %v, want triés", page.KnownIDs)
	}

	page, err = svc.Search(ctx, dto.JournalSearchCriteria{Kind: domainjournal.KindTodo})
	if err != nil {
		t.Fatalf("Search(kind): %v", err)
	}
	if len(page.Hits) != 1 || page.Hits[0].Item.Kind != domainjournal.KindTodo {
		t.Errorf("Search(kind=a_suivre) hits = %+v", page.Hits)
	}

	page, err = svc.Search(ctx, dto.JournalSearchCriteria{KB: "KB-0001"})
	if err != nil {
		t.Fatalf("Search(kb): %v", err)
	}
	if len(page.Hits) != 1 || page.Hits[0].Date != "2026-11-03" {
		t.Errorf("Search(kb=KB-0001) hits = %+v", page.Hits)
	}

	page, err = svc.Search(ctx, dto.JournalSearchCriteria{Query: "aucune correspondance"})
	if err != nil {
		t.Fatalf("Search(sans résultat): %v", err)
	}
	if len(page.Hits) != 0 {
		t.Errorf("Search(sans résultat) hits = %+v, want vide", page.Hits)
	}

	if _, err := svc.Search(ctx, dto.JournalSearchCriteria{Kind: "inconnu"}); !errors.Is(err, domainjournal.ErrInvalidKind) {
		t.Errorf("Search(kind invalide) err = %v, want ErrInvalidKind", err)
	}
}
