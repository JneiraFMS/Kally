package pages

import (
	"strings"
	"testing"
)

// TestSidebarTagsCollapsibleContract : la barre latérale plafonne les
// raccourcis de tags aux plus fréquents (top 8) et propose un bouton de
// divulgation accessible pour la liste complète.
func TestSidebarTagsCollapsibleContract(t *testing.T) {
	appJS := readAsset(t, "app.js")
	for _, want := range []string{
		"SIDEBAR_TOP_TAGS = 8",
		"sidebar-tags-list",
		"tag-more",
		"aria-expanded",
		"aria-controls",
		"Tous les tags (",
		"Réduire",
		"activeTags.includes",
	} {
		if !strings.Contains(appJS, want) {
			t.Errorf("app.js sans %q", want)
		}
	}
}

// TestSidebarTagsLayoutContract : la zone des tags défile en interne pour
// garder le pied de la sidebar visible, et les noms longs sont tronqués
// proprement.
func TestSidebarTagsLayoutContract(t *testing.T) {
	css := readAsset(t, "layout.css")
	for _, want := range []string{
		".sidebar-tags-list",
		"overflow-y: auto",
		".tag-shortcut-name",
		"text-overflow: ellipsis",
		"white-space: nowrap",
		".tag-more",
	} {
		if !strings.Contains(css, want) {
			t.Errorf("layout.css sans %q", want)
		}
	}
}
