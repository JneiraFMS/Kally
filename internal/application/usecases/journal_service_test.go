package usecases

import (
	"context"
	"errors"
	"fmt"
	"testing"

	"grz/internal/application"
	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"
)

// fakeJournalRepository est un double simple du port de persistance du
// journal pour les tests du use case.
type fakeJournalRepository struct {
	saved map[string]domainjournal.Day
}

func newFakeJournalRepository() *fakeJournalRepository {
	return &fakeJournalRepository{saved: map[string]domainjournal.Day{}}
}

func (f *fakeJournalRepository) Save(_ context.Context, day domainjournal.Day) error {
	f.saved[day.Date] = day
	return nil
}

func (f *fakeJournalRepository) Exists(_ context.Context, date string) (bool, error) {
	_, ok := f.saved[date]
	return ok, nil
}

func (f *fakeJournalRepository) ByDate(_ context.Context, date string) (*domainjournal.Day, error) {
	if day, ok := f.saved[date]; ok {
		return &day, nil
	}
	return nil, fmt.Errorf("%w: %s", domainjournal.ErrNotFound, date)
}

func (f *fakeJournalRepository) Entries(_ context.Context) ([]domainjournal.Day, error) {
	days := make([]domainjournal.Day, 0, len(f.saved))
	for _, day := range f.saved {
		days = append(days, day)
	}
	return days, nil
}

func (f *fakeJournalRepository) Delete(_ context.Context, date string) error {
	if _, ok := f.saved[date]; !ok {
		return fmt.Errorf("%w: %s", domainjournal.ErrNotFound, date)
	}
	delete(f.saved, date)
	return nil
}

// fakeKBRepository fournit les KB existantes au journal (choix du composeur
// et résolution des wikilinks).
type fakeKBRepository struct {
	items []domainkb.KB
}

func (f *fakeKBRepository) Save(context.Context, domainkb.KB) error { return nil }
func (f *fakeKBRepository) Exists(context.Context, string) (bool, error) {
	return false, nil
}
func (f *fakeKBRepository) FindAll(context.Context) ([]domainkb.KB, error) { return f.items, nil }
func (f *fakeKBRepository) FindByID(context.Context, string) (*domainkb.KB, error) {
	return nil, domainkb.ErrNotFound
}
func (f *fakeKBRepository) Delete(context.Context, string) error { return nil }

func newFakeKBRepository(ids ...string) *fakeKBRepository {
	items := make([]domainkb.KB, 0, len(ids))
	for _, id := range ids {
		items = append(items, domainkb.KB{ID: id})
	}
	return &fakeKBRepository{items: items}
}

// TestJournalServicePage : le journal liste les jours de la plus récente à
// la plus ancienne, signale si la note du jour existe et expose les KB
// existantes (composeur + wikilinks).
func TestJournalServicePage(t *testing.T) {
	repo := newFakeJournalRepository()
	svc := NewJournalService(repo, newFakeKBRepository("KB-0002", "KB-0001"))
	ctx := context.Background()

	page, err := svc.Page(ctx, "2026-11-03")
	if err != nil {
		t.Fatalf("Page() inattendu: %v", err)
	}
	if page.Today != "2026-11-03" || page.TodayExists {
		t.Errorf("Page() journal vide = %+v, want Today=2026-11-03 absent", page)
	}

	must := func(date, content string) {
		if _, err := svc.Create(ctx, dto.JournalInput{Date: date, Content: content}); err != nil {
			t.Fatalf("Create(%q): %v", date, err)
		}
	}
	must("2026-11-03", "note du jour")
	must("2026-01-15", "note ancienne")

	page, err = svc.Page(ctx, "2026-11-03")
	if err != nil {
		t.Fatalf("Page() inattendu: %v", err)
	}
	if !page.TodayExists {
		t.Errorf("Page() ne signale pas la note du jour existante")
	}
	if len(page.Entries) != 2 || page.Entries[0].Date != "2026-11-03" || page.Entries[1].Date != "2026-01-15" {
		t.Errorf("Page() entrées = %+v, want 2026-11-03 puis 2026-01-15", page.Entries)
	}
	if len(page.KnownIDs) != 2 || page.KnownIDs[0] != "KB-0001" || page.KnownIDs[1] != "KB-0002" {
		t.Errorf("Page() KnownIDs = %v, want [KB-0001 KB-0002] triés", page.KnownIDs)
	}
}

// TestJournalServiceCreateAndDuplicate : créer pour un jour couvert
// échoue (ErrAlreadyExists) sans écraser la note existante.
func TestJournalServiceCreateAndDuplicate(t *testing.T) {
	repo := newFakeJournalRepository()
	svc := NewJournalService(repo, newFakeKBRepository())
	ctx := context.Background()

	created, err := svc.Create(ctx, dto.JournalInput{Date: "2026-11-03", Content: "**note** du jour"})
	if err != nil {
		t.Fatalf("Create() inattendu: %v", err)
	}
	if len(created.Items) != 1 || created.Items[0].Content != "**note** du jour" || !created.Legacy() {
		t.Errorf("Create() = %+v, want note legacy conservée telle quelle", created)
	}

	_, err = svc.Create(ctx, dto.JournalInput{Date: "2026-11-03", Content: "autre"})
	if !errors.Is(err, application.ErrAlreadyExists) {
		t.Errorf("Create() doublon = %v, want ErrAlreadyExists", err)
	}
	if got := repo.saved["2026-11-03"].Items[0].Content; got != "**note** du jour" {
		t.Errorf("Create() doublon a écrasé le contenu: %q", got)
	}
}

// TestJournalServiceCreateValide : date invalide ou contenu vide refusés.
func TestJournalServiceCreateValide(t *testing.T) {
	svc := NewJournalService(newFakeJournalRepository(), newFakeKBRepository())
	ctx := context.Background()

	if _, err := svc.Create(ctx, dto.JournalInput{Date: "2026-02-30", Content: "x"}); !errors.Is(err, domainjournal.ErrInvalidDate) {
		t.Errorf("Create() 30 février = %v, want ErrInvalidDate", err)
	}
	if _, err := svc.Create(ctx, dto.JournalInput{Date: "2026-11-03", Content: "   "}); !errors.Is(err, domainjournal.ErrEmptyContent) {
		t.Errorf("Create() contenu blanc = %v, want ErrEmptyContent", err)
	}
}

// TestJournalServiceAddItemLegaсyAndStructured : ajouter une entrée crée le
// jour s'il n'existe pas (legacy si note simple sans métadonnées), sinon
// ajoute l'entrée en préservant les précédentes et leurs métadonnées.
func TestJournalServiceAddItemLegacyAndStructured(t *testing.T) {
	repo := newFakeJournalRepository()
	svc := NewJournalService(repo, newFakeKBRepository())
	ctx := context.Background()

	// Premier ajout legacy : simple note sans heure ni KB liée
	if _, err := svc.AddItem(ctx, dto.JournalItemInput{Date: "2026-11-03", Content: "note simple"}); err != nil {
		t.Fatalf("AddItem(1): %v", err)
	}
	if repo.saved["2026-11-03"].Legacy() != true {
		t.Errorf("AddItem(1) = %+v, want jour legacy", repo.saved["2026-11-03"])
	}

	// Ajout enrichi ensuite : les deux entrées coexistently avec métadonnées
	day, err := svc.AddItem(ctx, dto.JournalItemInput{
		Date: "2026-11-03", Time: "09:30", Kind: domainjournal.KindResolved,
		KBLink: "KB-0001", Content: "**résolu**",
	})
	if err != nil {
		t.Fatalf("AddItem(2): %v", err)
	}
	if len(day.Items) != 2 {
		t.Fatalf("AddItem(2) = %+v, want 2 entrées", day)
	}
	if day.Items[0].Content != "note simple" || day.Items[1].Time != "09:30" ||
		day.Items[1].Kind != domainjournal.KindResolved || day.Items[1].KBLink != "KB-0001" {
		t.Errorf("AddItem(2) entrées = %+v", day.Items)
	}

	// Validation : heure, type, KB liée, date, contenu
	cases := []struct {
		name  string
		input dto.JournalItemInput
		want  error
	}{
		{"date", dto.JournalItemInput{Date: "2026-02-30", Content: "x"}, domainjournal.ErrInvalidDate},
		{"heure", dto.JournalItemInput{Date: "2026-11-04", Time: "99:99", Content: "x"}, domainjournal.ErrInvalidTime},
		{"type", dto.JournalItemInput{Date: "2026-11-04", Kind: domainjournal.Kind("x"), Content: "x"}, domainjournal.ErrInvalidKind},
		{"kb", dto.JournalItemInput{Date: "2026-11-04", KBLink: "pas un id", Content: "x"}, domainjournal.ErrInvalidKBLink},
		{"contenu", dto.JournalItemInput{Date: "2026-11-04", Content: "  "}, domainjournal.ErrEmptyContent},
	}
	for _, tc := range cases {
		if _, err := svc.AddItem(ctx, tc.input); !errors.Is(err, tc.want) {
			t.Errorf("AddItem(%s) = %v, want %v", tc.name, err, tc.want)
		}
	}
}

// TestJournalServiceEntryAndNavigation : la fiche d'un jour expose la date
// des jours précédent (plus ancien) et suivant (plus récent), et les IDs
// connus pour les wikilinks.
func TestJournalServiceEntryAndNavigation(t *testing.T) {
	repo := newFakeJournalRepository()
	svc := NewJournalService(repo, newFakeKBRepository("KB-0009"))
	ctx := context.Background()

	for _, spec := range []struct{ date, content string }{
		{"2026-11-03", "recente"}, {"2026-11-02", "milieu"}, {"2026-10-30", "ancienne"},
	} {
		if _, err := svc.Create(ctx, dto.JournalInput{Date: spec.date, Content: spec.content}); err != nil {
			t.Fatalf("Create(%q): %v", spec.date, err)
		}
	}

	page, err := svc.Entry(ctx, "2026-11-02")
	if err != nil {
		t.Fatalf("Entry() inattendu: %v", err)
	}
	if page.Entry.Items[0].Content != "milieu" || page.Prev != "2026-10-30" || page.Next != "2026-11-03" {
		t.Errorf("Entry() = %+v, want content milieu prev 2026-10-30 next 2026-11-03", page)
	}
	if len(page.KnownIDs) != 1 || page.KnownIDs[0] != "KB-0009" {
		t.Errorf("Entry() KnownIDs = %v, want [KB-0009]", page.KnownIDs)
	}

	page, err = svc.Entry(ctx, "2026-10-30")
	if err != nil {
		t.Fatalf("Entry() inattendu: %v", err)
	}
	if page.Prev != "" || page.Next != "2026-11-02" {
		t.Errorf("Entry() extrémité ancienne = (%q, %q), want («» , 2026-11-02)", page.Prev, page.Next)
	}

	if _, err := svc.Entry(ctx, "2026-09-01"); !errors.Is(err, domainjournal.ErrNotFound) {
		t.Errorf("Entry() absent = %v, want ErrNotFound", err)
	}
}

// TestJournalServiceUpdateStructuredAndLegacy : le formulaire legacy
// remplace le contenu ; le formulaire structuré préserve les entrées et
// métadonnées soumises ; un contenu vide reste refusé.
func TestJournalServiceUpdateStructuredAndLegacy(t *testing.T) {
	repo := newFakeJournalRepository()
	svc := NewJournalService(repo, newFakeKBRepository())
	ctx := context.Background()

	if _, err := svc.Create(ctx, dto.JournalInput{Date: "2026-11-03", Content: "v1"}); err != nil {
		t.Fatalf("Create(): %v", err)
	}

	if _, err := svc.Update(ctx, dto.JournalInput{Date: "2026-11-03", Content: "v2"}); err != nil {
		t.Fatalf("Update() inattendu: %v", err)
	}
	if got := repo.saved["2026-11-03"].Items[0].Content; got != "v2" {
		t.Errorf("Update() contenu = %q, want v2", got)
	}
	if _, err := svc.Update(ctx, dto.JournalInput{Date: "2026-11-03", Content: "   "}); !errors.Is(err, domainjournal.ErrEmptyContent) {
		t.Errorf("Update() contenu blanc = %v, want ErrEmptyContent", err)
	}

	// Édition structurée : deux entrées avec métadonnées
	items := []dto.JournalItemInput{
		{Date: "2026-11-03", Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "premier"},
		{Date: "2026-11-03", Time: "10:00", Kind: domainjournal.KindTodo, KBLink: "", Content: "second"},
	}
	day, err := svc.Update(ctx, dto.JournalInput{Date: "2026-11-03", Items: items})
	if err != nil {
		t.Fatalf("Update(structuré): %v", err)
	}
	if len(day.Items) != 2 || day.Items[0].Time != "09:30" || day.Items[0].KBLink != "KB-0001" || day.Items[1].Kind != domainjournal.KindTodo {
		t.Errorf("Update(structuré) = %+v", day)
	}
	if len(repo.saved["2026-11-03"].Items) != 2 {
		t.Errorf("Update(structuré) non persisté: %+v", repo.saved["2026-11-03"])
	}

	if err := svc.Delete(ctx, "2026-11-03"); err != nil {
		t.Fatalf("Delete() inattendu: %v", err)
	}
	if _, ok := repo.saved["2026-11-03"]; ok {
		t.Errorf("Delete() a laissé l'entrée: %v", repo.saved)
	}
	if err := svc.Delete(ctx, "2026-11-03"); !errors.Is(err, domainjournal.ErrNotFound) {
		t.Errorf("Delete() absent = %v, want ErrNotFound", err)
	}
}
