package pages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// configRelPath / cssRelPath : chemins depuis le répertoire du package.
const (
	configRelPath = "../../tailwind.config.js"
	cssRelPath    = "../../web/static/tailwind.css"
)

// themeTokenNames : les tokens de palette couverts par les deux thèmes
// (map dark/light + :root + [data-theme="light"]).
var themeTokenNames = []string{
	"g-bg", "g-widget", "g-block", "g-hover", "g-border", "g-sep",
	"g-code", "g-accent", "g-accent-dim", "g-accent-text", "g-cyan",
	"g-hi", "g-text", "g-base", "g-muted", "g-subdue", "g-negative",
	"g-negative-text", "g-warning", "g-positive", "g-positive-text", "g-ink",
	"g-syn-keyword", "g-syn-string", "g-syn-comment", "g-syn-error",
	"g-syn-number", "g-syn-fn", "g-syn-type",
}

// wantPaletteValues : valeurs canoniques attendues du thème dark (Nord
// Dark : fond Polar Night 0 #2e3440, cartes #3b4252, accent #81a1c1) —
// dérive interdite. g-code est une couche PLUS PROFONDE que la carte ;
// g-negative-text / g-positive-text / g-accent-text / g-ink / g-syn-* sont
// les variantes calibrées AA (>= 4.5:1 sur toutes les surfaces utilisées).
var wantPaletteValues = map[string]string{
	"g-bg":            "#2e3440",
	"g-widget":        "#3b4252",
	"g-block":         "#434c5e",
	"g-hover":         "#434c5e",
	"g-border":        "#4c566a",
	"g-sep":           "#4c566a",
	"g-code":          "#262b36",
	"g-accent":        "#81a1c1",
	"g-accent-dim":    "#3b4a5c",
	"g-accent-text":   "#93c8d6",
	"g-cyan":          "#88c0d0",
	"g-hi":            "#eceff4",
	"g-text":          "#d8dee9",
	"g-base":          "#e5e9f0",
	"g-muted":         "#9aa5b8",
	"g-subdue":        "#7b88a1",
	"g-negative":      "#bf616a",
	"g-negative-text": "#efa9b0",
	"g-warning":       "#ebcb8b",
	"g-positive":      "#a3be8c",
	"g-positive-text": "#aecb95",

	"g-ink": "#2e3440",

	"g-syn-keyword": "#81a1c1",
	"g-syn-string":  "#a3be8c",
	"g-syn-comment": "#8a97ae",
	"g-syn-error":   "#d78189",
	"g-syn-number":  "#b48ead",
	"g-syn-fn":      "#88c0d0",
	"g-syn-type":    "#8fbcbb",
}

// wantLightValues : mode clair — Nord Light (fond Snow Storm 2 #eceff4,
// cartes #f8f9fc, accents Frost assombris pour la lisibilité >= 4.5:1).
var wantLightValues = map[string]string{
	"g-bg":            "#eceff4",
	"g-widget":        "#f8f9fc",
	"g-block":         "#e5e9f0",
	"g-hover":         "#e5e9f0",
	"g-border":        "#d8dee9",
	"g-sep":           "#d8dee9",
	"g-code":          "#e5e9f0",
	"g-accent":        "#81a1c1",
	"g-accent-dim":    "#d7e0eb",
	"g-accent-text":   "#43648c",
	"g-cyan":          "#43648c",
	"g-hi":            "#2e3440",
	"g-text":          "#4c566a",
	"g-base":          "#2e3440",
	"g-muted":         "#5a657b",
	"g-subdue":        "#7b8699",
	"g-negative":      "#bf616a",
	"g-negative-text": "#943943",
	"g-warning":       "#7a5c12",
	"g-positive":      "#a3be8c",
	"g-positive-text": "#476835",

	"g-ink": "#2e3440",

	"g-syn-keyword": "#43648c",
	"g-syn-string":  "#476835",
	"g-syn-comment": "#5b6578",
	"g-syn-error":   "#943943",
	"g-syn-number":  "#7a5473",
	"g-syn-fn":      "#3c6d7a",
	"g-syn-type":    "#43648c",
}

// TestThemePalettes : les deux palettes couvrent exactement les mêmes
// tokens, avec les valeurs canoniques attendues.
func TestThemePalettes(t *testing.T) {
	for _, name := range themeTokenNames {
		if paletteDark[name] != wantPaletteValues[name] {
			t.Errorf("paletteDark[%s] = %q, want %q", name, paletteDark[name], wantPaletteValues[name])
		}
		if paletteLight[name] != wantLightValues[name] {
			t.Errorf("paletteLight[%s] = %q, want %q", name, paletteLight[name], wantLightValues[name])
		}
	}
	for _, p := range []ThemeVars{paletteDark, paletteLight} {
		if len(p) != len(themeTokenNames) {
			t.Errorf("palette sans couverture complète : %d tokens, want %d", len(p), len(themeTokenNames))
		}
	}
}

// TestTailwindConfigUsesVars : tailwind.config.js doit référencer les
// variables CSS (le thème se bascule au runtime), plus le scan du Go.
func TestTailwindConfigUsesVars(t *testing.T) {
	data, err := os.ReadFile(filepath.Clean(configRelPath))
	if err != nil {
		t.Fatalf("tailwind.config.js introuvable: %v", err)
	}
	config := string(data)

	for _, name := range themeTokenNames {
		want := "'" + name + "': 'var(--" + name + ")'"
		if !strings.Contains(config, want) {
			t.Errorf("tailwind.config.js sans %s", want)
		}
	}
	for _, pattern := range []string{"./main.go", "./html/**/*.go", "./web/**/*.go"} {
		if !strings.Contains(config, "'"+pattern+"'") {
			t.Errorf("tailwind.config.js : content sans %s", pattern)
		}
	}
}

// TestGeneratedStylesheetUsesVars : la feuille générée ne doit pas coder en
// dur l'hexapole couleur (sinon la bascule claire est ignorée).
func TestGeneratedStylesheetUsesVars(t *testing.T) {
	data, err := os.ReadFile(filepath.Clean(cssRelPath))
	if err != nil {
		t.Fatalf("web/static/tailwind.css introuvable (lancer tools/build-css.sh): %v", err)
	}
	css := string(data)
	if strings.Contains(css, "0b0f17") {
		t.Errorf("feuille générée avec hex de fond en dur : le mode clair ne peut pas s'appliquer")
	}
	for _, rule := range []string{"--g-widget", "var(--g-hi)", ".font-mono", ".hidden"} {
		if !strings.Contains(css, rule) {
			t.Errorf("tailwind.css généré sans %s", rule)
		}
	}
	for _, rule := range []string{".w-9", ".shrink-0"} {
		if !strings.Contains(css, rule) {
			t.Errorf("tailwind.css généré sans la classe utilisée %s", rule)
		}
	}
}
