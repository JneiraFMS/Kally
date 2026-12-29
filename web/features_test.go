package web

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"grz/internal/application/usecases"
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"
)

func seedMetadataKB(t *testing.T, repo *fakeRepo, id, erreur, titre string, tags ...string) {
	t.Helper()
	k, err := domainkb.NewKB(id, erreur, "Notes", "Résolution type", tags...)
	if err != nil {
		t.Fatalf("NewKB(%q): %v", id, err)
	}
	k.Titre = titre
	k.TCodes = []string{"ME21N"}
	if err := repo.Save(context.Background(), k); err != nil {
		t.Fatalf("Save(%q): %v", id, err)
	}
}

func TestSidebarHandlerData(t *testing.T) {
	repo := newFakeRepo()
	journals := newFakeJournalRepo()
	seedMetadataKB(t, repo, "KB-0001", "Erreur un", "", "cc_flow", "mm")
	seedMetadataKB(t, repo, "KB-0002", "Erreur deux", "", "cc_flow")
	seedKB(t, repo, "KB-0003")
	seedStructuredDay(t, journals, "2026-11-03", domainjournal.Item{Time: "09:30", Kind: domainjournal.KindNote, Content: "Note du jour"})

	handler := NewSidebarHandler(
		usecases.NewKBService(repo, journals),
		usecases.NewJournalService(journals, repo),
	)
	req := httptest.NewRequest("GET", "/api/sidebar", nil)
	w := httptest.NewRecorder()
	handler.Data(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Data() status = %d", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
	var payload struct {
		KBCount       int `json:"kbCount"`
		JournalCount  int `json:"journalCount"`
		UntaggedCount int `json:"untaggedCount"`
		Tags          []struct {
			Name  string `json:"name"`
			Count int    `json:"count"`
		} `json:"tags"`
		KBs []struct {
			ID       string `json:"id"`
			Title    string `json:"title"`
			Complete bool   `json:"complete"`
			Response string `json:"response"`
		} `json:"kbs"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &payload); err != nil {
		t.Fatalf("JSON invalide: %v\n%s", err, w.Body.String())
	}
	if payload.KBCount != 3 || payload.UntaggedCount != 1 || payload.JournalCount != 1 {
		t.Errorf("compteurs = %+v", payload)
	}
	if len(payload.Tags) != 2 || payload.Tags[0].Name != "cc_flow" || payload.Tags[0].Count != 2 {
		t.Errorf("tags = %+v (attendu cc_flow en tête avec 2)", payload.Tags)
	}
	if len(payload.KBs) != 3 {
		t.Errorf("kbs = %d, want 3", len(payload.KBs))
	}
	for _, kb := range payload.KBs {
		if kb.ID == "KB-0001" && (kb.Title != "Erreur un" || !kb.Complete || kb.Response != "Résolution type") {
			t.Errorf("entrée palette KB-0001 = %+v", kb)
		}
	}
}

func TestKBHandlerUntaggedFilter(t *testing.T) {
	repo := newFakeRepo()
	seedKB(t, repo, "KB-0001", "cc_flow")
	seedKB(t, repo, "KB-0002")
	h := newTestHandler(repo)

	req := httptest.NewRequest("GET", "/?sans_tag=1", nil)
	w := httptest.NewRecorder()
	h.Home(w, req)

	body := w.Body.String()
	if !strings.Contains(body, `data-kb-open="KB-0002"`) {
		t.Errorf("la fiche sans tag doit apparaître dans le filtre Sans tag")
	}
	if strings.Contains(body, `data-kb-open="KB-0001"`) {
		t.Errorf("la fiche taguée ne doit pas apparaître dans le filtre Sans tag")
	}
}

func TestKBHandlerShowCheatSheet(t *testing.T) {
	repo := newFakeRepo()
	k, err := domainkb.NewKB("SAP-CHEAT-SHEET", "", "## 1. Transactions SAP essentielles\n\n| Transaction | Fonction |\n| --- | --- |\n| `ME21N` | Créer PO |\n\n## 2. Achats – PR\n\n| Transaction | Description |\n| --- | --- |\n| `ME51N` | Créer PR |\n\n## 7. IDocs et interfaces SAP\n\n| Transaction | Description |\n| --- | --- |\n| `WE02` | Afficher IDocs |\n", "", "sap")
	if err != nil {
		t.Fatal(err)
	}
	if err := repo.Save(context.Background(), k); err != nil {
		t.Fatal(err)
	}
	h := newTestHandler(repo)

	req := httptest.NewRequest("GET", "/cheatsheet", nil)
	w := httptest.NewRecorder()
	h.ShowCheatSheet(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("ShowCheatSheet status = %d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		"Aide-mémoire SAP", `id="cheat-search"`, `data-cheat-tab="essentielles"`, `data-cheat-tab="achats"`, `data-cheat-tab="idocs"`,
		`data-copy-code="ME21N"`, `data-copy-code="WE02"`, "Achats PR/PO",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page aide-mémoire sans %q", want)
		}
	}

	// Fiche source absente : état vide explicite, pas d'erreur serveur.
	empty := newTestHandler(newFakeRepo())
	w2 := httptest.NewRecorder()
	empty.ShowCheatSheet(w2, req)
	if w2.Code != http.StatusOK || !strings.Contains(w2.Body.String(), "Aucun aide-mémoire disponible") {
		t.Errorf("aide-mémoire sans fiche source : status=%d", w2.Code)
	}
}
