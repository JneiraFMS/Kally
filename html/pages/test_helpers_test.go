package pages

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
)

func renderNode(t *testing.T, node gomponents.Node) string {
	t.Helper()
	var buf bytes.Buffer
	if err := node.Render(&buf); err != nil {
		t.Fatalf("Render(): %v", err)
	}
	return buf.String()
}

func renderedPage(t *testing.T, node gomponents.Node) string {
	t.Helper()
	return renderNode(t, node)
}

func sampleKB(t *testing.T, id, errText, notes, resolution string, tags ...string) kb.KB {
	t.Helper()
	k, err := kb.NewKB(id, errText, notes, resolution, tags...)
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}
	return k
}

func sampleDetail(t *testing.T, id, resolution string) dto.KBDetail {
	t.Helper()
	k := sampleKB(t, id, "Please enter Purchasing org", "Notes de diagnostic", resolution, "cc_flow", "mm")
	k.Module = "MM"
	k.Modified = time.Date(2026, 11, 5, 10, 0, 0, 0, time.UTC)
	return dto.KBDetail{KB: k, KnownIDs: []string{id, "KB0111879"}}
}

func markdownDetailHTML(t *testing.T, id, errText, notes, resolution string) string {
	t.Helper()
	k := sampleKB(t, id, errText, notes, resolution, "demo")
	page := renderedPage(t, PageKBDetail("/kb/detail", dto.KBDetail{KB: k, KnownIDs: []string{id}}))
	return page
}

func mustDay(t *testing.T, date, kind string, contents ...string) domainjournal.Day {
	t.Helper()
	items := make([]domainjournal.Item, 0, len(contents))
	for _, content := range contents {
		item, err := domainjournal.NewItem("", domainjournal.Kind(kind), "", content)
		if err != nil {
			t.Fatalf("NewItem(): %v", err)
		}
		items = append(items, item)
	}
	day, err := domainjournal.NewDay(date, items)
	if err != nil {
		t.Fatalf("NewDay(): %v", err)
	}
	return day
}

// noNestedAnchors vérifie qu'aucun lien <a> n'est imbriqué dans un autre
// (HTML invalide : le navigateur referme le premier <a> et casse le DOM).
func noNestedAnchors(t *testing.T, html string) {
	t.Helper()
	depth := 0
	for i := 0; i < len(html); i++ {
		switch {
		case strings.HasPrefix(html[i:], "<a ") || strings.HasPrefix(html[i:], "<a>"):
			depth++
			if depth > 1 {
				start := max(0, i-60)
				end := min(len(html), i+60)
				t.Fatalf("un <a> est imbriqué dans un autre <a> (profondeur %d) autour de : ...%s...", depth, html[start:end])
			}
			i += 1
		case strings.HasPrefix(html[i:], "</a>"):
			if depth > 0 {
				depth--
			}
			i += 3
		}
	}
}

// cssRuleBody extrait le corps d'une règle CSS (entre l'accolade ouvrante et
// l'accolade fermante correspondante) depuis un contenu de fichier CSS.
func cssRuleBody(t *testing.T, css, selector string) string {
	t.Helper()
	idx := strings.Index(css, selector)
	if idx < 0 {
		t.Fatalf("sélecteur %q absent du CSS", selector)
	}
	rest := css[idx:]
	open := strings.Index(rest, "{")
	if open < 0 {
		t.Fatalf("règle %q non ouverte", selector)
	}
	closeIdx := strings.Index(rest[open:], "}")
	if closeIdx < 0 {
		t.Fatalf("règle %q non fermée", selector)
	}
	return rest[open : open+closeIdx+1]
}
