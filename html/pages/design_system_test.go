package pages

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func relativeLuminance(hex string) float64 {
	var r, g, b int
	if _, err := fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b); err != nil {
		panic("couleur invalide: " + hex)
	}
	channel := func(v int) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b)
}

func contrastRatio(fg, bg string) float64 {
	a := relativeLuminance(fg)
	b := relativeLuminance(bg)
	if a < b {
		a, b = b, a
	}
	return (a + 0.05) / (b + 0.05)
}

// TestTokensCSSMatchesPalette : web/assets/tokens.css est la source de
// vérité CSS ; les maps Go (paletteDark/paletteLight) doivent refléter
// exactement les mêmes valeurs pour que les tests de contraste restent
// valables.
func TestTokensCSSMatchesPalette(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "tokens.css"))
	if err != nil {
		t.Fatalf("tokens.css introuvable: %v", err)
	}
	css := string(data)
	if !strings.Contains(css, ":root {") || !strings.Contains(css, `[data-theme="light"] {`) {
		t.Fatalf("tokens.css : blocs :root / [data-theme=light] manquants")
	}
	rootStart := strings.Index(css, ":root {")
	lightStart := strings.Index(css, `[data-theme="light"] {`)
	rootBlock := css[rootStart:lightStart]
	lightBlock := css[lightStart:]
	for name, hex := range paletteDark {
		decl := "--" + name + ": " + hex + ";"
		if !strings.Contains(rootBlock, decl) {
			t.Errorf("tokens.css :root sans %q", decl)
		}
	}
	for name, hex := range paletteLight {
		decl := "--" + name + ": " + hex + ";"
		if !strings.Contains(lightBlock, decl) {
			t.Errorf("tokens.css [data-theme=light] sans %q", decl)
		}
	}
	// Tokens non colorés exigés par la spécification.
	for _, decl := range []string{
		"--sidebar-w: 240px;", "--topbar-h: 56px;", "--radius-sm: 6px;", "--radius-md: 8px;",
		"--radius-lg: 12px;", "--ease-settle: cubic-bezier(0.16, 1, 0.3, 1);",
		"--success-soft:", "--warning-soft:", "--danger-soft:",
		"@media (prefers-reduced-motion: reduce)", ":focus-visible", "scrollbar-gutter: stable",
	} {
		if !strings.Contains(css, decl) {
			t.Errorf("tokens.css sans %q", decl)
		}
	}
	if strings.Contains(css, "tailwind") {
		t.Errorf("tokens.css ne doit pas référencer Tailwind")
	}
}

// TestTokensContrastAA : chaque paire texte/fond réellement employée par
// les composants atteint 4.5:1 dans les deux thèmes Nord.
func TestTokensContrastAA(t *testing.T) {
	pairs := []struct {
		name   string
		fg, bg string
	}{
		{"texte sur fond", "text", "bg"},
		{"texte sur surface", "text", "surface"},
		{"texte sur surface-alt", "text", "surface-alt"},
		{"titre sur fond", "text-hi", "bg"},
		{"titre sur surface", "text-hi", "surface"},
		{"discret sur fond", "muted", "bg"},
		{"discret sur surface", "muted", "surface"},
		{"accent-texte sur fond", "accent-text", "bg"},
		{"accent-texte sur surface", "accent-text", "surface"},
		{"lien sur accent-soft", "accent-text", "accent-soft"},
		{"succès sur fond", "success", "bg"},
		{"succès sur surface", "success", "surface"},
		{"avertissement sur fond", "warning", "bg"},
		{"avertissement sur surface", "warning", "surface"},
		{"danger sur fond", "danger-text", "bg"},
		{"danger sur surface", "danger-text", "surface"},
		{"danger sur code", "danger-text", "code-bg"},
		{"encre sur accent", "on-accent", "accent"},
		{"encre sur accent-hover", "on-accent", "accent-hover"},
		{"texte code sur code", "code-text", "code-bg"},
		{"accent-texte sur code", "accent-text", "code-bg"},
		{"succès sur code", "success", "code-bg"},
		{"discret sur code", "muted", "code-bg"},
		{"frost sur code", "frost", "code-bg"},
	}
	for _, theme := range []struct {
		name string
		vars ThemeVars
	}{{"dark", paletteDark}, {"light", paletteLight}} {
		for _, pair := range pairs {
			fg, ok := theme.vars[pair.fg]
			if !ok {
				t.Errorf("%s : token %s absent", theme.name, pair.fg)
				continue
			}
			bg, ok := theme.vars[pair.bg]
			if !ok {
				t.Errorf("%s : token %s absent", theme.name, pair.bg)
				continue
			}
			if got := contrastRatio(fg, bg); got < 4.5 {
				t.Errorf("%s / %s : %s sur %s = %.2f:1 (< 4.5:1)", theme.name, pair.name, pair.fg, pair.bg, got)
			}
		}
	}
}

// TestAssetsNoTailwind : les feuilles et modules JS maison ne contiennent
// aucune dépendance CSS/JS externe (hors polices self-hosted) et aucun
// dialogue navigateur bloquant.
func TestAssetsNoTailwind(t *testing.T) {
	assetsDir := filepath.Join("..", "..", "web", "assets")
	files := []string{"tokens.css", "layout.css", "components.css", "app.js", "kb.js", "editor.js", "graph.js", "journal.js", "cheatsheet.js"}
	for _, name := range files {
		data, err := os.ReadFile(filepath.Join(assetsDir, name))
		if err != nil {
			t.Errorf("asset manquant %s: %v", name, err)
			continue
		}
		content := string(data)
		for _, forbidden := range []string{"window.confirm(", "window.alert(", "unpkg.com", "cdn.tailwindcss.com", "cdn.jsdelivr.net"} {
			if strings.Contains(content, forbidden) {
				t.Errorf("%s contient %q (interdit)", name, forbidden)
			}
		}
	}
	// Aucune classe utilitaire Tailwind ne doit subsister dans les pages Go.
	forbiddenClasses := []string{
		"max-w-[", "grid-cols-", "text-g-", "bg-g-", "border-g-", "rounded-xl", "rounded-full",
		"font-mono ", "line-clamp-", "hx-post", "hx-target", "w-9 h-9",
	}
	err := filepath.Walk(filepath.Join("..", "..", "html"), func(path string, info os.FileInfo, err error) error {
		if err != nil || info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return err
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		text := string(data)
		for _, token := range forbiddenClasses {
			if strings.Contains(text, token) {
				t.Errorf("%s contient encore la classe/attribut Tailwind/htmx %q", path, token)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk html: %v", err)
	}
}

// TestLayoutReferencesDesignAssets : le layout charge les trois feuilles
// maison + le module app.js, et jamais Tailwind ni htmx.
func TestLayoutReferencesDesignAssets(t *testing.T) {
	html := renderedPage(t, layout("T", "/", nil))
	for _, want := range []string{
		`href="/assets/tokens.css"`,
		`href="/assets/layout.css"`,
		`href="/assets/components.css"`,
		`type="module" src="/assets/app.js"`,
		`id="sidebar"`,
		`class="topbar"`,
		`id="kb-drawer"`,
		`id="command-palette"`,
		`id="grz-toasts"`,
		`href="/kb/new"`,
		`Nouvelle fiche`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("layout sans %q", want)
		}
	}
	for _, forbidden := range []string{"tailwind", "htmx", "unpkg", "fonts.googleapis.com", "fonts.gstatic.com"} {
		if strings.Contains(strings.ToLower(html), forbidden) {
			t.Errorf("layout contient encore %q", forbidden)
		}
	}
	// Le bouton « Nouvelle fiche » n'est jamais dupliqué (sidebar + topbar =
	// une seule occurrence du libellé action).
	if got := strings.Count(html, ">Nouvelle fiche</span>"); got != 1 {
		t.Errorf("bouton Nouvelle fiche rendu %d fois, want 1", got)
	}
	// Thème : init anti-FOUC AVANT les feuilles CSS, bascule unique.
	initIdx := strings.Index(html, "grz-theme-init")
	cssIdx := strings.Index(html, "/assets/tokens.css")
	if initIdx < 0 || cssIdx < 0 || initIdx > cssIdx {
		t.Errorf("script d'init du thème (%d) doit précéder la feuille CSS (%d)", initIdx, cssIdx)
	}
	for _, want := range []string{"localStorage", "prefers-color-scheme", `data-theme-toggle`, `id="theme-toggle"`, `aria-current="page"`} {
		if !strings.Contains(html, want) {
			t.Errorf("layout sans %q", want)
		}
	}
}

// TestTypographySelfHosted : Manrope, Plus Jakarta Sans et JetBrains Mono
// sont déclarées en @font-face self-hosted dans tokens.css (aucun CDN).
func TestTypographySelfHosted(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "tokens.css"))
	if err != nil {
		t.Fatalf("tokens.css introuvable: %v", err)
	}
	css := string(data)
	for _, want := range []string{
		`font-family: "Manrope"`,
		`font-family: "Plus Jakarta Sans"`,
		`font-family: "JetBrains Mono"`,
		`/assets/fonts/manrope-latin.woff2`,
		`/assets/fonts/plus-jakarta-sans.woff2`,
		`/assets/fonts/jetbrains-mono.woff2`,
		`font-display: swap`,
		`--font-display: "Manrope"`,
		`--font-sans: "Plus Jakarta Sans"`,
		`--font-mono: "JetBrains Mono"`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("tokens.css sans %q", want)
		}
	}
}
