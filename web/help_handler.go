package web

import (
	"embed"
	"log"
	"net/http"
	"strings"

	"grz/html/pages"
)

// Captures de la page d'aide (/aide), embarquées dans le binaire. Les
// fichiers sources vivent dans web/assets/help/ et sont servis par
// HelpHandler.Asset avec un cache immuable : toute recapture doit
// incrémenter helpAssetVersion dans html/pages/help.go.
//
//go:embed assets/help/*.webp
var helpAssetFS embed.FS

const helpAssetPrefix = "assets/help/"

// HelpHandler sert la page d'aide et ses captures. Aucune dépendance
// applicative : la page est statique et versionnée avec le binaire.
type HelpHandler struct{}

// NewHelpHandler construit l'adapter HTTP de la page d'aide.
func NewHelpHandler() *HelpHandler {
	return &HelpHandler{}
}

// Page rend la page d'aide complète (GET /aide).
func (h *HelpHandler) Page(w http.ResponseWriter, r *http.Request) {
	renderNode(w, pages.PageHelp(r.URL.Path))
}

// Asset sert une capture embarquée (GET /assets/help/{name}). Tout nom
// absent de l'embed répond 404 : aucune lecture du système de fichiers hôte
// n'a lieu.
func (h *HelpHandler) Asset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if name == "" || strings.Contains(name, "/") || strings.Contains(name, "\\") || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	data, err := helpAssetFS.ReadFile(helpAssetPrefix + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/webp")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if _, err := w.Write(data); err != nil {
		log.Printf("serve help asset %s: %v", name, err)
	}
}
