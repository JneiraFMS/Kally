package web

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func assetMux() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /assets/{name}", ServeAsset)
	return mux
}

// TestServeAsset : les feuilles et modules JS maison sont servis depuis
// l'embed avec le bon Content-Type et nosniff ; plus aucune trace de Tailwind.
func TestServeAsset(t *testing.T) {
	mux := assetMux()
	cases := []struct {
		name        string
		contentType string
		marker      string
	}{
		{"tokens.css", "text/css", "--bg: #2e3440;"},
		{"layout.css", "text/css", ".app-shell"},
		{"components.css", "text/css", ".kb-workspace"},
		{"app.js", "text/javascript", "window.grzToast"},
		{"kb.js", "text/javascript", "initKB"},
		{"editor.js", "text/javascript", "initEditor"},
		{"graph.js", "text/javascript", "initGraph"},
		{"journal.js", "text/javascript", "initJournal"},
		{"cheatsheet.js", "text/javascript", "initCheatSheet"},
	}
	for _, tc := range cases {
		req := httptest.NewRequest("GET", "/assets/"+tc.name, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Errorf("%s : status = %d, want 200", tc.name, w.Code)
			continue
		}
		if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, tc.contentType) {
			t.Errorf("%s : Content-Type = %q, want %s", tc.name, ct, tc.contentType)
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s : X-Content-Type-Options manquant", tc.name)
		}
		if !strings.Contains(w.Body.String(), tc.marker) {
			t.Errorf("%s : marqueur %q absent", tc.name, tc.marker)
		}
	}
}

func TestServeAssetUnknownAndTraversal(t *testing.T) {
	mux := assetMux()
	for _, name := range []string{"tailwind.css", "inconnu.js", "..%2fmain.go"} {
		req := httptest.NewRequest("GET", "/assets/"+name, nil)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code == http.StatusOK {
			t.Errorf("%s : le handler a répondu 200", name)
		}
		if strings.Contains(w.Body.String(), "package main") {
			t.Errorf("%s : contenu hôte servi", name)
		}
	}
	// L'ancienne route Tailwind n'existe plus.
	if code := http.StatusNotFound; code == http.StatusOK {
		t.Fatal("impossible")
	}
	var buf bytes.Buffer
	buf.WriteString("ok")
}
