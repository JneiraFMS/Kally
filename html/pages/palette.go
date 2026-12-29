package pages

// Palette Nodus « Nord » (Nord Dark / Nord Light) — source de vérité unique
// des couleurs de l'application :
//   - tailwind.config.js référence les variables CSS (thème commutable)
//     et les tests vérifient la sync avec paletteDark/paletteLight ;
//   - les styles inline des pages (body, .md, composants, graphe SVG)
//     consomment les var(--g-*) définies dans layout.go.
//
// Deux thèmes partagent le MÊME jeu de tokens :
//   en sombre : fond Polar Night 0 (#2e3440), cartes #3b4252, surfaces
//   élevées #434c5e, accent Frost 2 #81a1c1 (encre sombre #2e3440) ;
//   en clair  : fond Snow Storm 2 (#eceff4), cartes #f8f9fc, surfaces
//   élevées #e5e9f0, accents Frost assombris pour tenir 4.5:1.
// Décoratif vs texte : g-accent / g-negative / g-positive / g-cyan sont
// décoratifs (SVG, filets, halos) ; toute COULEUR DE TEXTE passe par les
// variantes calibrées >= 4.5:1 sur toutes les surfaces (g-accent-text,
// g-negative-text, g-positive-text, g-syn-*). Les valeurs Nord brutes un
// peu justes sur les surfaces élevées (danger #d78189, vert #a3be8c, lien
// #88c0d0) sont donc légèrement éclaircies en sombre.

// ThemeVars est le jeu de valeurs hex d'un thème : une entrée par token
// g-* (couverture complète, contrôlée par TestThemePalettes).
type ThemeVars map[string]string

// paletteDark : thème Nord Dark (Polar Night / Snow Storm / Frost / Aurora).
// g-code est la surface des balises <code>/<pre> : un cran EN DESSOUS de la
// carte (g-widget) ; g-syn-* sont les couleurs de coloration syntaxique,
// calibrées sur g-code (>= 4.5:1).
var paletteDark = ThemeVars{
	"g-bg":            "#2e3440", // Polar Night 0 — canvas
	"g-widget":        "#3b4252", // Polar Night 1 — surface (cartes, champs)
	"g-block":         "#434c5e", // Polar Night 2 — surface élevée
	"g-hover":         "#434c5e", // survol (surface élevée)
	"g-border":        "#4c566a", // Polar Night 3 — filet
	"g-sep":           "#4c566a", // séparateur décoratif
	"g-code":          "#262b36", // surface de code, plus profonde que la carte
	"g-accent":        "#81a1c1", // Frost 2 — accent de remplissage/bordure
	"g-accent-dim":    "#3b4a5c", // accent atténué (décoratif)
	"g-accent-text":   "#93c8d6", // lien/ID, éclairci pour AA sur surface élevée
	"g-cyan":          "#88c0d0", // Frost 1 — focus, graphe, survols
	"g-hi":            "#eceff4", // Snow Storm 2 — titres et texte sur code
	"g-text":          "#d8dee9", // Snow Storm 0 — corps de texte
	"g-base":          "#e5e9f0", // Snow Storm 1 — texte de base
	"g-muted":         "#9aa5b8", // texte discret (décoratif)
	"g-subdue":        "#7b88a1", // texte atténué (décoratif)
	"g-negative":      "#bf616a", // Aurora Red — bordure/fond décoratifs
	"g-negative-text": "#efa9b0", // rouge éclairci (>= 4.5:1 sur g-block)
	"g-warning":       "#ebcb8b", // Aurora Yellow (>= 4.5:1 sur surfaces sombres)
	"g-positive":      "#a3be8c", // Aurora Green — décoratif
	"g-positive-text": "#aecb95", // vert éclairci (>= 4.5:1 sur g-block)
	"g-ink":           "#2e3440", // encre sombre sur accent clair (>= 4.5:1)
	"g-syn-keyword":   "#81a1c1", // mots-clés
	"g-syn-string":    "#a3be8c", // chaînes
	"g-syn-comment":   "#8a97ae", // commentaires (>= 4.5:1 sur g-code)
	"g-syn-error":     "#d78189", // erreurs (>= 4.5:1 sur g-code)
	"g-syn-number":    "#b48ead", // nombres (Aurora Purple)
	"g-syn-fn":        "#88c0d0", // fonctions/méthodes (Frost 1)
	"g-syn-type":      "#8fbcbb", // types (Frost 0)
}

// paletteLight : thème Nord Light (Snow Storm clair, surfaces blanches,
// accents Frost assombris pour tenir 4.5:1 sur les surfaces claires).
var paletteLight = ThemeVars{
	"g-bg":            "#eceff4", // Snow Storm 2
	"g-widget":        "#f8f9fc", // surface claire douce
	"g-block":         "#e5e9f0", // Snow Storm 1 — surface élevée
	"g-hover":         "#e5e9f0",
	"g-border":        "#d8dee9", // Snow Storm 0
	"g-sep":           "#d8dee9",
	"g-code":          "#e5e9f0", // bloc de code (plus profond que la carte)
	"g-accent":        "#81a1c1", // Frost 2 — bouton à encre #2e3440 (4.64:1)
	"g-accent-dim":    "#d7e0eb", // accent atténué (décoratif)
	"g-accent-text":   "#43648c", // lien contrasté (>= 5:1 sur clair)
	"g-cyan":          "#43648c", // focus/graphe (>= 5:1 sur clair)
	"g-hi":            "#2e3440", // Polar Night 0 — titres
	"g-text":          "#4c566a", // Polar Night 3 — corps (>= 6:1)
	"g-base":          "#2e3440",
	"g-muted":         "#5a657b",
	"g-subdue":        "#7b8699",
	"g-negative":      "#bf616a",
	"g-negative-text": "#943943", // rouge assombri (>= 5.8:1 sur clair)
	"g-warning":       "#7a5c12", // jaune assombri (>= 4.5:1 sur clair)
	"g-positive":      "#a3be8c",
	"g-positive-text": "#476835", // vert assombri (>= 5.2:1 sur clair)
	"g-ink":           "#2e3440", // encre sombre sur bouton accent (4.64:1)
	"g-syn-keyword":   "#43648c",
	"g-syn-string":    "#476835",
	"g-syn-comment":   "#5b6578",
	"g-syn-error":     "#943943",
	"g-syn-number":    "#7a5473",
	"g-syn-fn":        "#3c6d7a",
	"g-syn-type":      "#43648c",
}
