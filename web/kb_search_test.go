package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	domainkb "grz/internal/domain/kb"
)

func seedSearchKB(t *testing.T, repo *fakeRepo, id, erreur, notes, resolution string, tags ...string) {
	t.Helper()
	k, err := domainkb.NewKB(id, erreur, notes, resolution, tags...)
	if err != nil {
		t.Fatalf("NewKB(%s): %v", id, err)
	}
	if err := repo.Save(context.Background(), k); err != nil {
		t.Fatalf("Save(%s): %v", id, err)
	}
}

// TestKBHandlerSearch : GET /kb/search cherche dans le contenu complet
// (insensible aux accents), filtre par tag, affiche des résultats surlignés
// et ignore les filtres invalides.
func TestKBHandlerSearch(t *testing.T) {
	repo := newFakeRepo()
	seedSearchKB(t, repo, "KB-0001", "Échec facture", "diagnostic SAP", "Corriger avec ME22N", "incident", "mm")
	seedSearchKB(t, repo, "KB-0002", "Autre", "Le stock négatif", "Ajuster", "sd")
	h := newTestHandler(repo)

	req := httptest.NewRequest("GET", "/kb/search?q=NEGATIF", nil)
	w := httptest.NewRecorder()
	h.Search(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Search() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{
		"Rechercher dans les KB",
		`action="/kb/search"`,
		"KB-0002",
		`<mark class="search-mark">négatif</mark>`,
		"1 résultat",
		"Réinitialiser",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("Search(q=NEGATIF) sans %q:\n%s", want, body)
		}
	}
	if strings.Contains(body, "KB-0001") {
		t.Errorf("Search(q=NEGATIF) ne doit pas retourner KB-0001:\n%s", body)
	}

	req = httptest.NewRequest("GET", "/kb/search?tag=mm", nil)
	w = httptest.NewRecorder()
	h.Search(w, req)
	body = w.Body.String()
	if !strings.Contains(body, "KB-0001") || strings.Contains(body, "KB-0002") {
		t.Errorf("Search(tag=mm) ne filtre pas correctement:\n%s", body)
	}

	// Filtre invalide : ignoré, pas de 500 ; la recherche reste utilisable.
	req = httptest.NewRequest("GET", "/kb/search?tag=bad%20tag!", nil)
	w = httptest.NewRecorder()
	h.Search(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Search(filtre invalide) status = %d, want 200", w.Code)
	}
	if body := w.Body.String(); !strings.Contains(body, "KB-0001") || !strings.Contains(body, "KB-0002") {
		t.Errorf("Search(filtre invalide) doit tout retourner:\n%s", body)
	}

	req = httptest.NewRequest("GET", "/kb/search?q=introuvable", nil)
	w = httptest.NewRecorder()
	h.Search(w, req)
	if body := w.Body.String(); !strings.Contains(body, "Aucune KB ne correspond à cette recherche") {
		t.Errorf("Search(sans résultat) sans message dédié:\n%s", body)
	}
}

// TestKBHandlerSearchEmpty : sans aucune KB, la recherche affiche un état
// vide et le formulaire reste disponible.
func TestKBHandlerSearchEmpty(t *testing.T) {
	h := newTestHandler(newFakeRepo())
	req := httptest.NewRequest("GET", "/kb/search", nil)
	w := httptest.NewRecorder()
	h.Search(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("Search() status = %d, want 200", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{`action="/kb/search"`, "Aucune KB enregistrée"} {
		if !strings.Contains(body, want) {
			t.Errorf("Search(base vide) sans %q:\n%s", want, body)
		}
	}
}
