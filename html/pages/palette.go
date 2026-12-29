package pages

// Palette Nodus « Nord » (Nord Dark / Nord Light) — miroir Go de la source
// de vérité CSS `web/assets/tokens.css` (variables sémantiques `--*`).
// Les tests (palette_test.go, contrast_test.go) vérifient que tokens.css
// déclare exactement ces valeurs et que chaque paire texte/fond employée
// atteint 4.5:1 (WCAG AA) dans les deux thèmes.

// ThemeVars est le jeu de valeurs hex d'un thème.
type ThemeVars map[string]string

// paletteDark : thème Nord sombre (Polar Night par défaut sur :root).
var paletteDark = ThemeVars{
	"bg":            "#2e3440",
	"surface":       "#343b49",
	"surface-alt":   "#3b4252",
	"hover":         "#434c5e",
	"border":        "#4c566a",
	"border-subtle": "#404859",
	"text-hi":       "#eceff4",
	"text":          "#d8dee9",
	"muted":         "#9aa5b8",
	"accent":        "#81a1c1",
	"accent-hover":  "#88c0d0",
	"accent-soft":   "#3a4759",
	"accent-text":   "#88c0d0",
	"frost":         "#88c0d0",
	"on-accent":     "#242933",
	"code-bg":       "#242933",
	"code-text":     "#e5e9f0",
	"success":       "#a3be8c",
	"warning":       "#ebcb8b",
	"danger":        "#e2868f",
	"danger-text":   "#efa9b0",
}

// paletteLight : thème Nord clair (Snow Storm, [data-theme="light"]).
var paletteLight = ThemeVars{
	"bg":            "#eceff4",
	"surface":       "#f8f9fc",
	"surface-alt":   "#e5e9f0",
	"hover":         "#dfe5ee",
	"border":        "#cfd7e3",
	"border-subtle": "#dde3ec",
	"text-hi":       "#2e3440",
	"text":          "#434c5e",
	"muted":         "#556177",
	"accent":        "#3f6089",
	"accent-hover":  "#335073",
	"accent-soft":   "#dce5f0",
	"accent-text":   "#2e5375",
	"frost":         "#3b6f7e",
	"on-accent":     "#f8f9fc",
	"code-bg":       "#e5e9f0",
	"code-text":     "#2e3440",
	"success":       "#466b32",
	"warning":       "#7a5812",
	"danger":        "#9a3742",
	"danger-text":   "#9a3742",
}
