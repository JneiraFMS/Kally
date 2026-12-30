package web

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func helpMux() *http.ServeMux {
	mux := http.NewServeMux()
	h := NewHelpHandler()
	mux.HandleFunc("GET /aide", h.Page)
	mux.HandleFunc("GET /assets/help/{name}", h.Asset)
	return mux
}

func TestHelpHandlerPage(t *testing.T) {
	mux := helpMux()
	req := httptest.NewRequest("GET", "/aide", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Page() status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", ct)
	}
	body := w.Body.String()
	for _, want := range []string{
		`<h1>Aide</h1>`,
		`id="help-toc"`,
		`href="/aide" class="nav-item" aria-current="page"`,
		`src="/assets/help/accueil-split.webp?v=1"`,
		`Raccourcis clavier`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("page /aide sans %q", want)
		}
	}
}

func TestHelpHandlerAsset(t *testing.T) {
	mux := helpMux()
	req := httptest.NewRequest("GET", "/assets/help/accueil-split.webp", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("Asset() status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); ct != "image/webp" {
		t.Errorf("Content-Type = %q, want image/webp", ct)
	}
	if w.Header().Get("X-Content-Type-Options") != "nosniff" {
		t.Errorf("X-Content-Type-Options manquant")
	}
	if cc := w.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Errorf("Cache-Control = %q, want immutable", cc)
	}
	body := w.Body.Bytes()
	if len(body) < 12 || string(body[0:4]) != "RIFF" || string(body[8:12]) != "WEBP" {
		t.Errorf("la capture servie n'est pas un WebP valide")
	}
}

func TestHelpHandlerAssetEveryEmbeddedFileServed(t *testing.T) {
	mux := helpMux()
	entries, err := helpAssetFS.ReadDir("assets/help")
	if err != nil {
		t.Fatalf("ReadDir(assets/help): %v", err)
	}
	if len(entries) == 0 {
		t.Fatal("aucune capture embarquée")
	}
	for _, entry := range entries {
		req := httptest.NewRequest("GET", "/assets/help/"+entry.Name(), nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("%s : status = %d, want 200", entry.Name(), w.Code)
		}
	}
}

func TestHelpHandlerAssetUnknownAndTraversal(t *testing.T) {
	mux := helpMux()
	for _, name := range []string{"inconnu.webp", "..%2fmain.go", "..", "accueil-split.png"} {
		req := httptest.NewRequest("GET", "/assets/help/"+name, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code == http.StatusOK {
			t.Errorf("%s : le handler a répondu 200", name)
		}
		if strings.Contains(w.Body.String(), "package main") {
			t.Errorf("%s : contenu hôte servi", name)
		}
	}
}

// TestHelpShortcutAndPaletteContract : l'aide est accessible depuis la
// palette de commandes et par le raccourci clavier « ? ».
func TestHelpShortcutAndPaletteContract(t *testing.T) {
	data, err := os.ReadFile("assets/app.js")
	if err != nil {
		t.Fatalf("app.js introuvable: %v", err)
	}
	js := string(data)
	for _, want := range []string{
		`label: "Ouvrir l'aide"`,
		`window.location.href = "/aide"`,
		`event.key === "?"`,
	} {
		if !strings.Contains(js, want) {
			t.Errorf("app.js sans %q", want)
		}
	}
}
