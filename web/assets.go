package web

import (
	"embed"
	"log"
	"net/http"
	"strings"
)

// Les feuilles de styles et modules JS de l'interface sont écrits à la main
// (CSS moderne + ES modules vanilla) et embarqués dans le binaire : aucune
// dépendance CSS/JS externe, aucun CDN.
//
//go:embed assets/*.css assets/*.js
var assetFiles embed.FS

// assetPathPrefix : préfixe des fichiers dans l'embed.FS.
const assetPathPrefix = "assets/"

// assetFonts : polices variables embarquées (Manrope, Plus Jakarta Sans,
// JetBrains Mono) — typographie self-hosted, aucune dépendance réseau.
//
//go:embed assets/fonts/*.woff2
var assetFonts embed.FS

// fontPathPrefix : chemin des fichiers de police dans l'embed.FS.
const fontPathPrefix = "assets/fonts/"

// ServeAsset sert un fichier CSS ou JS embarqué (/assets/{name}). Tout nom
// inconnu ou hors de l'ensemble embarqué répond 404 : aucune lecture du
// système de fichiers hôte n'a lieu.
func ServeAsset(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	if strings.Contains(name, "/") || strings.Contains(name, "..") {
		http.NotFound(w, r)
		return
	}
	data, err := assetFiles.ReadFile(assetPathPrefix + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	switch {
	case strings.HasSuffix(name, ".css"):
		w.Header().Set("Content-Type", "text/css; charset=utf-8")
	case strings.HasSuffix(name, ".js"):
		w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
	default:
		w.Header().Set("Content-Type", "application/octet-stream")
	}
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// Pas de cache agressif : les fichiers sont régénérés à chaque build.
	w.Header().Set("Cache-Control", "no-cache")
	if _, err := w.Write(data); err != nil {
		log.Printf("serve asset %s: %v", name, err)
	}
}

// ServeFont sert un fichier de police embarqué (/assets/fonts/{name}).
// Le nom est contraint à l'ensemble embarqué : tout autre nom est 404, et
// aucune lecture du système de fichiers hôte n'a lieu. Cache immuable car
// le binaire embarque une copie finale.
func ServeFont(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	data, err := assetFonts.ReadFile(fontPathPrefix + name)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Content-Type", "font/woff2")
	// nosniff : le type de contenu déclaré est la seule interprétation
	// possible (police de sécurité passive).
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	if _, err := w.Write(data); err != nil {
		log.Printf("serve font %s: %v", name, err)
	}
}
