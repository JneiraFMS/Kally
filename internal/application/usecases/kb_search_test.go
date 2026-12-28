package usecases

import (
	"context"
	"errors"
	"slices"
	"testing"

	"grz/internal/application/dto"
	domainkb "grz/internal/domain/kb"
)

// TestKBServiceSearch : la recherche plein texte s'appuie sur toutes les KB,
// trime les critères, filtre par tag, expose les tags connus triés et
// propage les erreurs du dépôt.
func TestKBServiceSearch(t *testing.T) {
	repo := newFakeRepository()
	repo.items["KB-0001"] = domainKB(t, "KB-0001", "incident", "mm")
	repo.items["KB-0002"] = domainKB(t, "KB-0002", "kpi", "sd")
	service := NewKBService(repo, newFakeJournalRepository())

	page, err := service.Search(context.Background(), dto.KBSearchCriteria{
		Query: "  INCIDENT  ",
		Tag:   "  MM  ",
	})
	if err != nil {
		t.Fatalf("Search(): %v", err)
	}
	if page.Criteria.Query != "INCIDENT" || page.Criteria.Tag != "mm" {
		t.Errorf("Search() critères non trimmés = %+v", page.Criteria)
	}
	if len(page.Hits) != 1 || page.Hits[0].KB.ID != "KB-0001" {
		t.Errorf("Search() hits = %+v, want KB-0001", page.Hits)
	}
	if !slices.Equal(page.KnownTags, []string{"incident", "kpi", "mm", "sd"}) {
		t.Errorf("Search() KnownTags = %v, want triés", page.KnownTags)
	}

	page, err = service.Search(context.Background(), dto.KBSearchCriteria{Tag: "kpi"})
	if err != nil {
		t.Fatalf("Search(tag): %v", err)
	}
	if len(page.Hits) != 1 || page.Hits[0].KB.ID != "KB-0002" {
		t.Errorf("Search(tag=kpi) hits = %+v, want KB-0002", page.Hits)
	}

	page, err = service.Search(context.Background(), dto.KBSearchCriteria{Tag: "bad tag!"})
	if err != nil {
		t.Fatalf("Search(tag invalide): %v", err)
	}
	if page.Criteria.Tag != "" || len(page.Hits) != 2 {
		t.Errorf("Search(tag invalide) = %+v, want tag ignoré et 2 hits", page)
	}

	page, err = service.Search(context.Background(), dto.KBSearchCriteria{Query: "introuvable"})
	if err != nil {
		t.Fatalf("Search(sans résultat): %v", err)
	}
	if len(page.Hits) != 0 {
		t.Errorf("Search(sans résultat) hits = %+v, want vide", page.Hits)
	}

	failing := &failingKBRepo{err: errors.New("boom")}
	failingService := NewKBService(failing, newFakeJournalRepository())
	if _, err := failingService.Search(context.Background(), dto.KBSearchCriteria{Query: "x"}); !errors.Is(err, failing.err) {
		t.Errorf("Search(erreur repo) err = %v, want %v", err, failing.err)
	}
}

type failingKBRepo struct{ err error }

func (r *failingKBRepo) Save(context.Context, domainkb.KB) error                { return r.err }
func (r *failingKBRepo) Exists(context.Context, string) (bool, error)           { return false, r.err }
func (r *failingKBRepo) FindAll(context.Context) ([]domainkb.KB, error)         { return nil, r.err }
func (r *failingKBRepo) FindByID(context.Context, string) (*domainkb.KB, error) { return nil, r.err }
func (r *failingKBRepo) Delete(context.Context, string) error                   { return r.err }
