package pages

import (
	"strings"
	"testing"
)

// TestPrimaryButtonHoverKeepsAccentContrast : le hover de .nord-btn-primary
// garde le couple documenté g-accent/g-ink ; pas de fond g-cyan avec g-ink.
func TestPrimaryButtonHoverKeepsAccentContrast(t *testing.T) {
	html := renderedPage(t, layout("T", "/", nil))
	// Literal découpé : le scan Tailwind lit aussi les tests Go et garderait
	// la classe obsolète dans web/static/tailwind.css.
	if strings.Contains(html, "hover:bg-g-"+"cyan") {
		t.Errorf("classe hover obsolète encore référencée")
	}
	base := cssRuleBody(t, html, ".nord-btn-primary {")
	for _, want := range []string{"background-color: var(--g-accent)", "color: var(--g-ink)"} {
		if !strings.Contains(base, want) {
			t.Errorf(".nord-btn-primary sans %q :\n%s", want, base)
		}
	}
	if start := strings.Index(html, ".nord-btn-primary:hover"); start >= 0 {
		end := strings.Index(html[start:], "}")
		if end >= 0 && strings.Contains(html[start:start+end], "var(--g-cyan)") {
			t.Errorf(".nord-btn-primary:hover utilise g-cyan comme fond avec g-ink (2.05:1 en clair) :\n%s", html[start:start+end])
		}
	}
}
