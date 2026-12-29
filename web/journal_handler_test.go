package web

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"grz/internal/application/usecases"
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"
)

// fakeJournalRepo est un double simple du port de persistance du journal.
type fakeJournalRepo struct {
	saved map[string]domainjournal.Day
}

func newFakeJournalRepo() *fakeJournalRepo {
	return &fakeJournalRepo{saved: map[string]domainjournal.Day{}}
}

func (f *fakeJournalRepo) Save(_ context.Context, day domainjournal.Day) error {
	f.saved[day.Date] = day
	return nil
}

func (f *fakeJournalRepo) Exists(_ context.Context, date string) (bool, error) {
	_, ok := f.saved[date]
	return ok, nil
}

func (f *fakeJournalRepo) ByDate(_ context.Context, date string) (*domainjournal.Day, error) {
	if day, ok := f.saved[date]; ok {
		return &day, nil
	}
	return nil, fmt.Errorf("journal: %w: %s", domainjournal.ErrNotFound, date)
}

func (f *fakeJournalRepo) Entries(_ context.Context) ([]domainjournal.Day, error) {
	days := make([]domainjournal.Day, 0, len(f.saved))
	for _, day := range f.saved {
		days = append(days, day)
	}
	return days, nil
}

func (f *fakeJournalRepo) Delete(_ context.Context, date string) error {
	if _, ok := f.saved[date]; !ok {
		return fmt.Errorf("journal: %w: %s", domainjournal.ErrNotFound, date)
	}
	delete(f.saved, date)
	return nil
}

// fakeKBRepo expose des KB existantes au journal (choix du composeur et
// résolution des wikilinks).
type fakeKBRepo struct {
	items []domainkb.KB
}

func (f *fakeKBRepo) Save(context.Context, domainkb.KB) error { return nil }
func (f *fakeKBRepo) Exists(context.Context, string) (bool, error) {
	return false, nil
}
func (f *fakeKBRepo) FindAll(context.Context) ([]domainkb.KB, error) { return f.items, nil }
func (f *fakeKBRepo) FindByID(context.Context, string) (*domainkb.KB, error) {
	return nil, domainkb.ErrNotFound
}
func (f *fakeKBRepo) Delete(context.Context, string) error { return nil }

func newFakeKBRepo(ids ...string) *fakeKBRepo {
	items := make([]domainkb.KB, 0, len(ids))
	for _, id := range ids {
		items = append(items, domainkb.KB{ID: id})
	}
	return &fakeKBRepo{items: items}
}

func seedJournalEntry(t *testing.T, repo *fakeJournalRepo, date, content string) {
	t.Helper()
	day, err := domainjournal.NewDay(date, []domainjournal.Item{
		{Kind: domainjournal.KindNote, Content: content},
	})
	if err != nil {
		t.Fatalf("NewDay(%q): %v", date, err)
	}
	if err := repo.Save(context.Background(), day); err != nil {
		t.Fatalf("Save(%q): %v", date, err)
	}
}

func seedStructuredDay(t *testing.T, repo *fakeJournalRepo, date string, items ...domainjournal.Item) {
	t.Helper()
	day, err := domainjournal.NewDay(date, items)
	if err != nil {
		t.Fatalf("NewDay(%q): %v", date, err)
	}
	if err := repo.Save(context.Background(), day); err != nil {
		t.Fatalf("Save(%q): %v", date, err)
	}
}

// newTestJournalHandler injecte l'application journal (use cases réels
// sur le fake) dans l'adaptateur HTTP.
func newTestJournalHandler(repo *fakeJournalRepo, kbRepo *fakeKBRepo) *JournalHandler {
	return NewJournalHandler(usecases.NewJournalService(repo, kbRepo))
}

// journalMux câble les routes réelles du journal : les handlers à
// PathValue ({date}) exigent un routage réel (rchooser), les tests suivent
// donc exactement main.go.
func journalMux(repo *fakeJournalRepo) *http.ServeMux {
	return journalMuxWithKB(repo, newFakeKBRepo())
}

func journalMuxWithKB(repo *fakeJournalRepo, kbRepo *fakeKBRepo) *http.ServeMux {
	h := newTestJournalHandler(repo, kbRepo)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /journal", h.Page)
	mux.HandleFunc("GET /journal/search", h.Search)
	mux.HandleFunc("POST /journal/entry", h.AddEntry)
	mux.HandleFunc("GET /journal/new", h.ShowNewForm)
	mux.HandleFunc("POST /journal", h.Create)
	mux.HandleFunc("GET /journal/{date}", h.ShowEntry)
	mux.HandleFunc("GET /journal/{date}/edit", h.ShowEditForm)
	mux.HandleFunc("POST /journal/edit", h.UpdateEntry)
	mux.HandleFunc("POST /journal/delete", h.Delete)
	return mux
}

func get(t *testing.T, mux *http.ServeMux, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("GET", target, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

func post(t *testing.T, mux *http.ServeMux, target string, hx bool, form url.Values) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest("POST", target, strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	if hx {
		req.Header.Set("HX-Request", "true")
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)
	return w
}

// TestJournalHandlerPageRendersEntriesAndToday : la page journal liste les
// entrées (les plus récentes d'abord), propose le composeur et de créer la
// note du jour quand elle n'existe pas ; quand elle existe, elle est ouvrable.
func TestJournalHandlerPageRendersEntriesAndToday(t *testing.T) {
	repo := newFakeJournalRepo()
	today := journalToday()
	seedJournalEntry(t, repo, "2026-01-01", "panneau de substitution")
	mux := journalMuxWithKB(repo, newFakeKBRepo("KB-0001"))

	body := get(t, mux, "/journal").Body.String()
	if !strings.Contains(body, "/journal/2026-01-01") {
		t.Errorf("Page() sans entrée du journal: %s", body)
	}
	if !strings.Contains(body, "Créer la note du jour") {
		t.Errorf("Page() sans bouton de création de la note du jour")
	}
	if strings.Contains(body, "Ouvrir la note du jour") {
		t.Errorf("Page() propose d'ouvrir une note inexistante")
	}
	for _, want := range []string{`action="/journal/entry"`, "KB-0001", "Ajouter"} {
		if !strings.Contains(body, want) {
			t.Errorf("Page() composeur sans %q", want)
		}
	}

	seedJournalEntry(t, repo, today, "note dejà creee")
	body = get(t, mux, "/journal").Body.String()
	if !strings.Contains(body, "/journal/"+today) {
		t.Errorf("Page() sans lien vers la note du jour existante")
	}
	if strings.Contains(body, "Créer la note du jour") {
		t.Errorf("Page() propose encore de créer la note du jour")
	}
}

// TestJournalHandlerAddEntry : POST /journal/entry ajoute une entrée au jour
// courant avec l'heure serveur, le type et la KB liée, puis redirige vers le
// journal (303 natif, HX-Redirect htmx).
func TestJournalHandlerAddEntry(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMuxWithKB(repo, newFakeKBRepo("KB-0001"))
	today := journalToday()

	form := url.Values{
		"content": {"**correctif** appliqué"},
		"kind":    {"resolu"},
		"kb":      {"KB-0001"},
	}
	w := post(t, mux, "/journal/entry", false, form)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("AddEntry() status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/journal" {
		t.Errorf("AddEntry() Location = %q, want /journal", loc)
	}
	day, ok := repo.saved[today]
	if !ok || len(day.Items) != 1 {
		t.Fatalf("AddEntry() n'a pas ajouté l'entrée: %+v", repo.saved)
	}
	item := day.Items[0]
	if item.Kind != domainjournal.KindResolved || item.KBLink != "KB-0001" || item.Content != "**correctif** appliqué" {
		t.Errorf("AddEntry() entrée = %+v", item)
	}
	if !regexp.MustCompile(`^([01]\d|2[0-3]):[0-5]\d$`).MatchString(item.Time) {
		t.Errorf("AddEntry() heure serveur = %q, want HH:MM", item.Time)
	}

	// Un second ajout le même jour conserve la première entrée et ajoute la
	// seconde.
	w = post(t, mux, "/journal/entry", true, url.Values{"content": {"suite"}, "kind": {"a_suivre"}})
	if w.Code != http.StatusOK {
		t.Errorf("AddEntry(htmx) status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("HX-Redirect"); got != "/journal" {
		t.Errorf("AddEntry(htmx) HX-Redirect = %q, want /journal", got)
	}
	if day = repo.saved[today]; len(day.Items) != 2 || day.Items[1].Kind != domainjournal.KindTodo {
		t.Errorf("AddEntry(second) = %+v, want 2 entrées dont une à suivre", day)
	}
}

// TestJournalHandlerAddEntryValidation : une entrée invalide (contenu vide,
// type inconnu, KB liée invalide) renvoie 400 en ré-affichant le journal avec
// le brouillon conservé.
func TestJournalHandlerAddEntryValidation(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)

	tests := []struct {
		name string
		form url.Values
		want string
	}{
		{"contenu vide", url.Values{"content": {"   "}, "kind": {"note"}}, "contenu de la note vide"},
		{"type inconnu", url.Values{"content": {"brouillon"}, "kind": {"inconnu"}}, "type d&#39;entrée inconnu"},
		{"kb invalide", url.Values{"content": {"brouillon"}, "kind": {"note"}, "kb": {"pas un id"}}, "KB liée invalide"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := post(t, mux, "/journal/entry", false, tt.form)
			if w.Code != http.StatusBadRequest {
				t.Errorf("AddEntry(%s) status = %d, want 400", tt.name, w.Code)
			}
			body := w.Body.String()
			if !strings.Contains(body, tt.want) {
				t.Errorf("AddEntry(%s) sans message %q", tt.name, tt.want)
			}
			if len(repo.saved) != 0 {
				t.Errorf("AddEntry(%s) a persisté une entrée invalide", tt.name)
			}
		})
	}

	// Le brouillon est restauré dans le composeur après erreur.
	w := post(t, mux, "/journal/entry", false, url.Values{
		"content": {"brouillon conservé"},
		"kind":    {"a_suivre"},
		"kb":      {"pas un id"},
	})
	if w.Code != http.StatusBadRequest {
		t.Fatalf("AddEntry(erreur) status = %d, want 400", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{"brouillon conservé", `data-journal-kind="a_suivre" aria-pressed="true"`, `name="kind" value="a_suivre"`} {
		if !strings.Contains(body, want) {
			t.Errorf("AddEntry(erreur) composeur sans %q", want)
		}
	}
}

// TestJournalHandlerCreateSavesAndRedirects : POST /journal enregistre la
// note libre datée puis ramène sur le journal (303 natif, HX-Redirect htmx).
func TestJournalHandlerCreateSavesAndRedirects(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)

	form := url.Values{"date": {"2026-11-03"}, "content": {"**note libre** du jour"}}
	w := post(t, mux, "/journal", true, form)

	if w.Code != 200 {
		t.Errorf("Create(htmx) status = %d, want 200", w.Code)
	}
	if got := w.Header().Get("HX-Redirect"); got != "/journal" {
		t.Errorf("Create(htmx) HX-Redirect = %q, want /journal", got)
	}
	if saved := repo.saved["2026-11-03"].Items[0].Content; saved != "**note libre** du jour" {
		t.Errorf("Create() content = %q, want conservé tel quel", saved)
	}

	// Flux natif : 303 vers le journal (repo neuf : couvrir le même jour
	// avec le même repo serait un doublon voulu)
	repo2 := newFakeJournalRepo()
	w = post(t, journalMux(repo2), "/journal", false, form)
	if w.Code != http.StatusSeeOther {
		t.Errorf("Create() natif status = %d, want 303", w.Code)
	}
	if _, ok := repo2.saved["2026-11-03"]; !ok {
		t.Errorf("Create() natif n'a pas sauvegardé l'entrée")
	}
}

// TestJournalHandlerCreateRefusesDuplicateDay : créer une deuxième note
// pour un jour couvert est refusé avec un lien vers l'entrée existante,
// sans écraser le contenu original.
func TestJournalHandlerCreateRefusesDuplicateDay(t *testing.T) {
	repo := newFakeJournalRepo()
	seedJournalEntry(t, repo, "2026-11-03", "contenu original")
	mux := journalMux(repo)

	w := post(t, mux, "/journal", false, url.Values{"date": {"2026-11-03"}, "content": {"ÉCRASE"}})

	if w.Code != http.StatusConflict {
		t.Errorf("Create(doublon) status = %d, want 409", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, "déjà") {
		t.Errorf("Create(doublon) sans message: %s", body)
	}
	if !strings.Contains(body, "/journal/2026-11-03") {
		t.Errorf("Create(doublon) sans lien vers l'entrée existante")
	}
	if saved := repo.saved["2026-11-03"].Items[0].Content; saved != "contenu original" {
		t.Errorf("Create(doublon) a écrasé le contenu: %q", saved)
	}
}

// TestJournalHandlerCreateValidation : date invalide ou contenu vierge
// conservés, champ fautif signalé (classe thémée, jamais couleur inline).
func TestJournalHandlerCreateValidation(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)

	tests := []struct {
		name     string
		form     url.Values
		wantCode int
		want     string
	}{
		{name: "date invalide", form: url.Values{"date": {"2026-02-30"}, "content": {"x"}}, wantCode: http.StatusBadRequest, want: "field-date"},
		{name: "contenu vide", form: url.Values{"date": {"2026-11-03"}, "content": {"   "}}, wantCode: http.StatusBadRequest, want: "field-content"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := post(t, mux, "/journal", false, tt.form)

			if w.Code != tt.wantCode {
				t.Errorf("Create(%s) status = %d, want %d", tt.name, w.Code, tt.wantCode)
			}
			body := w.Body.String()
			if !strings.Contains(body, tt.want) || !strings.Contains(body, "field-error") {
				t.Errorf("Create(%s) sans signal du champ fautif %q", tt.name, tt.want)
			}
			// Les valeurs saisies sont conservées (flux sans JavaScript)
			if !strings.Contains(body, `name="content"`) {
				t.Errorf("Create(%s) sans formulaire ré-affiché", tt.name)
			}
		})
	}
}

// TestJournalHandlerSearch : GET /journal/search chercher dans le contenu
// complet (insensible aux accents), filtre par type et KB liée, affiche des
// résultats surlignés et ignore les filtres invalides.
func TestJournalHandlerSearch(t *testing.T) {
	repo := newFakeJournalRepo()
	seedJournalEntry(t, repo, "2026-11-01", "Correctif appliqué pour l'article SAP")
	seedStructuredDay(t, repo, "2026-11-03",
		domainjournal.Item{Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "diagnostic résolu"},
		domainjournal.Item{Time: "14:05", Kind: domainjournal.KindTodo, Content: "relancer le fournisseur"},
	)
	mux := journalMuxWithKB(repo, newFakeKBRepo("KB-0001", "KB-0002"))

	w := get(t, mux, "/journal/search?q=applique")
	if w.Code != http.StatusOK {
		t.Fatalf("Search() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		"Rechercher dans le journal",
		`action="/journal/search"`,
		"2026-11-01",
		`<mark class="search-mark">appliqué</mark>`,
		"1 résultat",
		"Réinitialiser",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Search(applique) sans %q:\n%s", want, body)
		}
	}

	w = get(t, mux, "/journal/search?kind=a_suivre")
	body = w.Body.String()
	if !strings.Contains(body, "relancer le fournisseur") || strings.Contains(body, "diagnostic résolu") {
		t.Errorf("Search(kind=a_suivre) ne filtre pas correctement:\n%s", body)
	}

	w = get(t, mux, "/journal/search?kb=KB-0001")
	body = w.Body.String()
	if !strings.Contains(body, "diagnostic résolu") || !strings.Contains(body, `value="KB-0001" selected`) {
		t.Errorf("Search(kb=KB-0001) ne filtre pas correctement:\n%s", body)
	}

	// Filtres invalides : ignorés, pas de 500 ; la recherche reste utilisable.
	w = get(t, mux, "/journal/search?kind=inconnu&kb=pas+un+id")
	if w.Code != http.StatusOK {
		t.Fatalf("Search(filtres invalides) status = %d, want 200", w.Code)
	}
	body = w.Body.String()
	if !strings.Contains(body, "3 résultats") {
		t.Errorf("Search(filtres invalides) doit tout retourner:\n%s", body)
	}

	w = get(t, mux, "/journal/search?q=introuvable")
	body = w.Body.String()
	if !strings.Contains(body, "Aucune entrée ne correspond à cette recherche") {
		t.Errorf("Search(sans résultat) sans message dédié:\n%s", body)
	}
}

// TestJournalHandlerSearchEmptyJournal : sans aucune entrée, la recherche
// affiche un état vide et le formulaire reste disponible.
func TestJournalHandlerSearchEmptyJournal(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)
	w := get(t, mux, "/journal/search")
	if w.Code != http.StatusOK {
		t.Fatalf("Search() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{`action="/journal/search"`, "Le journal est vide"} {
		if !strings.Contains(body, want) {
			t.Errorf("Search(journal vide) sans %q:\n%s", want, body)
		}
	}
}

// TestJournalHandlerShowEntryRendersMarkdownAndNavigation : la fiche d'une
// note rend son markdown, la date en clair et la navigation
// précédent/suivant ; une note absente retourne 404.
func TestJournalHandlerShowEntryRendersMarkdownAndNavigation(t *testing.T) {
	repo := newFakeJournalRepo()
	seedJournalEntry(t, repo, "2026-11-01", "ancienne")
	seedJournalEntry(t, repo, "2026-11-03", "note avec **gras**")
	mux := journalMux(repo)

	w := get(t, mux, "/journal/2026-11-03")
	if w.Code != 200 {
		t.Fatalf("ShowEntry() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		"3 novembre 2026",            // la date en clair (Logseq)
		"<strong>gras</strong>",      // le markdown libre est rendu
		`href="/journal/2026-11-01"`, // le jour précédent est navigable
		"/journal/2026-11-03/edit",   // l'édition est proposée
	} {
		if !strings.Contains(body, want) {
			t.Errorf("ShowEntry() sans %q", want)
		}
	}

	if code := get(t, mux, "/journal/2026-10-30").Code; code != http.StatusNotFound {
		t.Errorf("ShowEntry(absente) status = %d, want 404", code)
	}
}

// TestJournalHandlerEditFormPrefilledAndSave : le formulaire d'édition
// legacy est prérempli (date figée, contenu éditable) ; l'enregistrement
// conserve la date et repart vers sa fiche.
func TestJournalHandlerEditFormPrefilledAndSave(t *testing.T) {
	repo := newFakeJournalRepo()
	seedJournalEntry(t, repo, "2026-11-03", "contenu d'origine")
	mux := journalMux(repo)

	w := get(t, mux, "/journal/2026-11-03/edit")
	if w.Code != 200 {
		t.Fatalf("ShowEditForm() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	if !strings.Contains(body, `value="2026-11-03"`) || !strings.Contains(body, `readonly`) {
		t.Errorf("ShowEditForm() sans date figée: %s", body)
	}
	if !strings.Contains(body, "contenu d&#39;origine") {
		t.Errorf("ShowEditForm() sans contenu prérempli: %s", body)
	}

	w = post(t, mux, "/journal/edit", false, url.Values{"date": {"2026-11-03"}, "content": {"contenu modifié"}})
	if w.Code != http.StatusSeeOther {
		t.Errorf("UpdateEntry() status = %d, want 303", w.Code)
	}
	if loc := w.Header().Get("Location"); loc != "/journal/2026-11-03" {
		t.Errorf("UpdateEntry() Location = %q, want /journal/2026-11-03", loc)
	}
	if got := repo.saved["2026-11-03"].Items[0].Content; got != "contenu modifié" {
		t.Errorf("UpdateEntry() content = %q, want contenu modifié", got)
	}
}

// TestJournalHandlerStructuredEdit : un jour enrichi expose un formulaire
// structuré multi-entrées ; POST /journal/edit avec structured=1 remplace
// les entrées en conservant leurs métadonnées ; une erreur de validation
// renvoie 400 avec le formulaire structuré ré-affiché.
func TestJournalHandlerStructuredEdit(t *testing.T) {
	repo := newFakeJournalRepo()
	seedStructuredDay(t, repo, "2026-11-03",
		domainjournal.Item{Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "premier"},
		domainjournal.Item{Time: "14:05", Kind: domainjournal.KindTodo, Content: "second"},
	)
	mux := journalMuxWithKB(repo, newFakeKBRepo("KB-0001"))

	w := get(t, mux, "/journal/2026-11-03/edit")
	if w.Code != 200 {
		t.Fatalf("ShowEditForm(structuré) status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		`name="structured" value="1"`,
		`name="item_count" value="2"`,
		`name="item_0_time"`,
		`value="09:30"`,
		`value="resolu" selected`,
		`name="item_0_kb"`,
		`value="KB-0001" selected`,
		`name="item_0_content"`,
		"premier",
		`name="item_1_time"`,
		"second",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("ShowEditForm(structuré) sans %q: %s", want, body)
		}
	}

	form := url.Values{
		"date":           {"2026-11-03"},
		"structured":     {"1"},
		"item_count":     {"2"},
		"item_0_time":    {"10:15"},
		"item_0_kind":    {"resolu"},
		"item_0_kb":      {"KB-0001"},
		"item_0_content": {"premier modifié"},
		"item_1_time":    {"15:00"},
		"item_1_kind":    {"note"},
		"item_1_kb":      {""},
		"item_1_content": {"second modifié"},
	}
	w = post(t, mux, "/journal/edit", false, form)
	if w.Code != http.StatusSeeOther {
		t.Fatalf("UpdateEntry(structuré) status = %d, want 303: %s", w.Code, w.Body.String())
	}
	day := repo.saved["2026-11-03"]
	if len(day.Items) != 2 {
		t.Fatalf("UpdateEntry(structuré) = %d entrées, want 2", len(day.Items))
	}
	if day.Items[0] != (domainjournal.Item{Time: "10:15", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "premier modifié"}) {
		t.Errorf("UpdateEntry(structuré) item 0 = %+v", day.Items[0])
	}
	if day.Items[1] != (domainjournal.Item{Time: "15:00", Kind: domainjournal.KindNote, Content: "second modifié"}) {
		t.Errorf("UpdateEntry(structuré) item 1 = %+v", day.Items[1])
	}

	// Validation : heure invalide sur une entrée structurée → 400, formulaire
	// structuré ré-affiché avec les valeurs saisies.
	bad := url.Values{
		"date":           {"2026-11-03"},
		"structured":     {"1"},
		"item_count":     {"1"},
		"item_0_time":    {"99:99"},
		"item_0_kind":    {"resolu"},
		"item_0_kb":      {"KB-0001"},
		"item_0_content": {"contenu conservé"},
	}
	w = post(t, mux, "/journal/edit", false, bad)
	if w.Code != http.StatusBadRequest {
		t.Errorf("UpdateEntry(invalide) status = %d, want 400", w.Code)
	}
	body = w.Body.String()
	for _, want := range []string{
		"heure invalide",
		`name="structured" value="1"`,
		"contenu conservé",
		"99:99",
		`value="KB-0001" selected`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("UpdateEntry(invalide) sans %q: %s", want, body)
		}
	}
}

// TestJournalHandlerDeleteRemovesEntry : POST /journal/delete retire
// l'entrée et ramène au journal ; absente → 404.
func TestJournalHandlerDeleteRemovesEntry(t *testing.T) {
	repo := newFakeJournalRepo()
	seedJournalEntry(t, repo, "2026-11-03", "x")
	mux := journalMux(repo)

	w := post(t, mux, "/journal/delete", false, url.Values{"date": {"2026-11-03"}})

	if w.Code != http.StatusSeeOther {
		t.Errorf("Delete() status = %d, want 303", w.Code)
	}
	if _, ok := repo.saved["2026-11-03"]; ok {
		t.Errorf("Delete() a laissé l'entrée")
	}

	// Absente : 404 avec message
	w = get(t, mux, "/journal/2026-11-03")
	if w.Code != http.StatusNotFound {
		t.Errorf("ShowEntry(supprimée) status = %d, want 404", w.Code)
	}
}

// TestJournalHandlerErrorPagesEscapeInput : une date frauduleuse passée en
// URL n'apparaît jamais comme HTML brut dans le message d'erreur.
func TestJournalHandlerErrorPagesEscapeInput(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)

	payload := `<img src=x onerror=alert(1)>`
	w := get(t, mux, "/journal/"+url.PathEscape(payload))

	body := w.Body.String()
	if strings.Contains(body, "<img ") {
		t.Errorf("ShowEntry() injecte du HTML brut dans le message 404")
	}
	if !strings.Contains(body, "&lt;img ") {
		t.Errorf("ShowEntry() n'échappe pas le texte du message")
	}
}

// TestJournalHandlerShowNewFormBackfill : la création d'une note proposée
// "`?date=` pour rattraper" (backfill) préremplit le formulaire avec cette date.
func TestJournalHandlerShowNewFormBackfill(t *testing.T) {
	repo := newFakeJournalRepo()
	mux := journalMux(repo)

	w := get(t, mux, "/journal/new?date=2026-10-30")
	if w.Code != 200 {
		t.Fatalf("ShowNewForm() status = %d, want 200", w.Code)
	}
	if body := w.Body.String(); !strings.Contains(body, `value="2026-10-30"`) {
		t.Errorf("ShowNewForm(backfill) date non préremplie: %s", body)
	}

	// Une date invalide en query ne doit pas polluer le formulaire
	q := url.Values{"date": {"handwritten garbage"}}
	w = get(t, mux, "/journal/new?"+q.Encode())
	if w.Code != 200 {
		t.Fatalf("ShowNewForm(date invalide) status = %d, want 200", w.Code)
	}
	if body := w.Body.String(); strings.Contains(body, "handwritten garbage") {
		t.Errorf("ShowNewForm() date invalide propagée dans la page")
	}
}
