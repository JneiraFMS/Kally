package pages

import (
	"strings"
	"testing"

	kb "grz/internal/domain/kb"
)

func sampleGraphKB(t *testing.T) []kb.KB {
	t.Helper()
	k1 := sampleKB(t, "KB1", "Erreur un", "Voir [[KB2]] et ME21N", "Résolution", "cc_flow")
	k2 := sampleKB(t, "KB2", "Erreur deux", "Notes", "Résolution", "cc_flow", "sap")
	return []kb.KB{k1, k2}
}

func TestPageKBGraphToolbarCanvasInspector(t *testing.T) {
	html := renderedPage(t, PageKBGraph("/kb/graph", sampleGraphKB(t)))
	for _, want := range []string{
		`data-graph-page="1"`,
		`id="graph-search"`, `placeholder="Localiser un nœud…"`, `role="combobox"`, `id="graph-suggestions"`,
		`data-graph-layer="tag"`, `data-graph-layer="tcode"`, `data-graph-layer="link"`,
		`data-graph-zoom="out"`, `data-graph-zoom="in"`, `data-graph-zoom="reset"`, `id="graph-zoom-level"`, `100 %`,
		`data-graph-svg="1"`, `id="kg-viewport"`, `class="graph-svg"`,
		`class="kg-node kg-node-kb"`, `class="kg-node kg-node-tag"`, `class="kg-node kg-node-tcode"`,
		`data-node-kind="kb"`, `data-node-kind="tag"`, `data-node-kind="tcode"`,
		`data-edge-kind="tag"`, `data-edge-kind="tcode"`, `data-edge-kind="link"`,
		`class="kg-edge kg-edge-link"`, `kg-diamond`, `kg-square`, `kg-dot`,
		`data-graph-svg`, `id="kg-inspection"`, `class="graph-inspector"`,
		`class="inspector-stats"`, `Fiches`, `Tags`, `T-codes`, `Liens`,
		`id="graph-node-title"`, `id="graph-node-detail"`, `id="graph-node-action"`, `id="graph-neighbors"`, `id="graph-neighbor-list"`,
		`data-action-label="Ouvrir la fiche"`, `data-action-label="Filtrer les fiches"`, `data-action-label="Rechercher les fiches"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("graphe sans %q", want)
		}
	}
	// Le graphe ne porte plus de script inline : le comportement vit dans graph.js.
	if strings.Contains(html, "kg-highlight-js") {
		t.Errorf("le graphe contient encore son script inline")
	}
	// Filtre tag : les nœuds tag portent l'URL de filtre.
	if !strings.Contains(html, `/?tag=cc_flow`) {
		t.Errorf("nœud tag sans URL de filtre /?tag=cc_flow")
	}
	if !strings.Contains(html, `/kb/graph?node=`) && !strings.Contains(html, `data-action-href="/kb/detail?id=KB1"`) {
		t.Errorf("nœud KB sans action d'ouverture de fiche")
	}
}

func TestPageKBGraphStatsCounts(t *testing.T) {
	html := renderedPage(t, PageKBGraph("/kb/graph", sampleGraphKB(t)))
	// 2 fiches, 2 tags (cc_flow, sap), 1 T-code (ME21N), 1 lien explicite.
	for _, want := range []string{
		`<span class="stat-value mono tabular">2</span><span class="stat-label">Fiches</span>`,
		`<span class="stat-value mono tabular">2</span><span class="stat-label">Tags</span>`,
		`<span class="stat-value mono tabular">1</span><span class="stat-label">T-codes</span>`,
		`<span class="stat-value mono tabular">1</span><span class="stat-label">Liens</span>`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("compteurs du graphe sans %q", want)
		}
	}
}

func TestPageKBGraphNoScrollContainer(t *testing.T) {
	html := renderedPage(t, PageKBGraph("/kb/graph", sampleGraphKB(t)))
	if !strings.Contains(html, `class="graph-canvas"`) {
		t.Errorf("conteneur du graphe absent")
	}
	css := readAsset(t, "components.css")
	rule := cssRuleBody(t, css, ".graph-svg {")
	if !strings.Contains(rule, "width: 100%") {
		t.Errorf("le SVG du graphe doit s'adapter à la largeur disponible :\n%s", rule)
	}
}

func TestGraphScriptContract(t *testing.T) {
	graphJS := readAsset(t, "graph.js")
	for _, want := range []string{
		"data-graph-layer", "data-graph-zoom", "data-graph-svg", "kg-dim", "kg-hot",
		"dblclick", "pointerdown", "pointermove", "wheel", "graph-suggestions",
		"graph-neighbor-list", "graph-node-action", "get(\"node\")",
	} {
		if !strings.Contains(graphJS, want) {
			t.Errorf("graph.js sans %q", want)
		}
	}
}
