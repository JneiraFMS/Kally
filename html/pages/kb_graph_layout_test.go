package pages

import (
	"fmt"
	"math"
	"strings"
	"testing"

	kb "grz/internal/domain/kb"
)

func clusterGraphKBs(t *testing.T) []kb.KB {
	t.Helper()
	kbs := make([]kb.KB, 0, 13)
	for i := 0; i < 4; i++ {
		kbs = append(kbs, sampleKB(t, fmt.Sprintf("KA%02d", i), "Erreur alpha", "", "", "alpha"))
	}
	for i := 0; i < 4; i++ {
		kbs = append(kbs, sampleKB(t, fmt.Sprintf("KB%02d", i), "Erreur beta", "", "", "beta"))
	}
	for i := 0; i < 4; i++ {
		notes := ""
		if i == 0 {
			notes = "Voir [[KC01]]"
		}
		kbs = append(kbs, sampleKB(t, fmt.Sprintf("KC%02d", i), "Erreur gamma", notes, "", "gamma"))
	}
	kbs = append(kbs, sampleKB(t, "KISO", "Erreur isolée", "", ""))
	return kbs
}

func TestGraphLayoutDeterministicAndBounded(t *testing.T) {
	kbs := clusterGraphKBs(t)
	graph := kb.BuildGraph(kbs)
	positions, posOf := graphLayout(graph, kbs)
	again, _ := graphLayout(graph, kbs)

	if len(positions) != len(graph.Nodes) {
		t.Fatalf("positions = %d, nœuds = %d", len(positions), len(graph.Nodes))
	}
	for i := range positions {
		p, q := positions[i], again[i]
		if p.Node.ID != q.Node.ID || p.X != q.X || p.Y != q.Y {
			t.Errorf("layout non déterministe pour %s : (%v,%v) vs (%v,%v)", p.Node.ID, p.X, p.Y, q.X, q.Y)
		}
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			t.Errorf("position invalide pour %s : (%v,%v)", p.Node.ID, p.X, p.Y)
		}
		if p.X < graphPadding || p.X > graphViewSize-graphPadding || p.Y < graphPadding || p.Y > graphViewSize-graphPadding {
			t.Errorf("nœud %s hors cadre : (%v,%v)", p.Node.ID, p.X, p.Y)
		}
		if got, ok := posOf[p.Node.ID]; !ok || got.X != p.X || got.Y != p.Y {
			t.Errorf("posOf incohérent pour %s", p.Node.ID)
		}
	}
}

func TestGraphLayoutNodesDoNotOverlap(t *testing.T) {
	kbs := clusterGraphKBs(t)
	positions, _ := graphLayout(kb.BuildGraph(kbs), kbs)
	for i := 0; i < len(positions); i++ {
		for j := i + 1; j < len(positions); j++ {
			a, b := positions[i], positions[j]
			d := math.Hypot(a.X-b.X, a.Y-b.Y)
			if minDist := a.Extent + b.Extent; d < minDist {
				t.Errorf("nœuds %s et %s trop proches : %.1f < %.1f", a.Node.ID, b.Node.ID, d, minDist)
			}
		}
	}
}

func TestGraphLayoutClustersBySharedTag(t *testing.T) {
	kbs := clusterGraphKBs(t)
	positions, _ := graphLayout(kb.BuildGraph(kbs), kbs)
	posOf := make(map[string]graphNodePos, len(positions))
	for _, p := range positions {
		posOf[p.Node.ID] = p
	}
	dist := func(a, b graphNodePos) float64 {
		return math.Hypot(a.X-b.X, a.Y-b.Y)
	}
	avgIntra := func(prefix string) float64 {
		total, count := 0.0, 0
		for i := 0; i < 4; i++ {
			for j := i + 1; j < 4; j++ {
				total += dist(posOf[fmt.Sprintf("%s%02d", prefix, i)], posOf[fmt.Sprintf("%s%02d", prefix, j)])
				count++
			}
		}
		return total / float64(count)
	}
	intra := (avgIntra("KA") + avgIntra("KB") + avgIntra("KC")) / 3
	interTotal, interCount := 0.0, 0
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			interTotal += dist(posOf[fmt.Sprintf("KA%02d", i)], posOf[fmt.Sprintf("KB%02d", j)])
			interCount++
		}
	}
	inter := interTotal / float64(interCount)
	if intra >= inter {
		t.Errorf("les fiches d'un même tag devraient être plus proches : intra=%.1f inter=%.1f", intra, inter)
	}
}

func TestGraphLayoutIsNotConcentricRings(t *testing.T) {
	kbs := clusterGraphKBs(t)
	positions, _ := graphLayout(kb.BuildGraph(kbs), kbs)
	radii := make([]float64, 0, len(positions))
	for _, p := range positions {
		if p.Node.Kind != kb.GraphNodeKB {
			continue
		}
		radii = append(radii, math.Hypot(p.X-graphCenterX, p.Y-graphCenterY))
	}
	minR, maxR := math.Inf(1), 0.0
	for _, r := range radii {
		minR = math.Min(minR, r)
		maxR = math.Max(maxR, r)
	}
	if maxR-minR < 20 {
		t.Errorf("les KB restent sur un anneau régulier (rayons %.1f..%.1f)", minR, maxR)
	}
}

func TestGraphLayoutMarksMajorNodesAndScalesExtent(t *testing.T) {
	kbs := clusterGraphKBs(t)
	graph := kb.BuildGraph(kbs)
	positions, _ := graphLayout(graph, kbs)
	majorSeen := false
	for _, p := range positions {
		if p.Node.Kind == kb.GraphNodeTag && p.Node.Label == "alpha" {
			if !p.Major {
				t.Errorf("le tag alpha (4 KB) devrait être majeur")
			}
			if p.Extent <= 8 {
				t.Errorf("le tag alpha devrait grossir avec son degré, extent=%.2f", p.Extent)
			}
		}
		if p.Node.Kind == kb.GraphNodeKB && p.Degree > 0 && p.Extent <= 6 {
			t.Errorf("une KB reliée devrait avoir une taille > 6, extent=%.2f", p.Extent)
		}
		if p.Major {
			majorSeen = true
		}
	}
	if !majorSeen {
		t.Errorf("aucun nœud majeur désigné")
	}
	html := renderedPage(t, PageKBGraph("/kb/graph", kbs))
	if !strings.Contains(html, `data-major="1"`) {
		t.Errorf("le HTML du graphe ne marque aucun nœud majeur")
	}
}

func TestGraphZoomLabelsAndDragContract(t *testing.T) {
	css := readAsset(t, "components.css")
	for _, want := range []string{
		`data-graph-zoom-level="far"`, `[data-major="1"]`, `.kg-node.kg-dragging`, `.graph-svg.is-dragging-node`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("components.css sans %q", want)
		}
	}
	graphJS := readAsset(t, "graph.js")
	for _, want := range []string{
		"setNodePosition", "updateIncidentEdges", "is-dragging-node", "data-graph-zoom-level", "suppressClick", "has-active",
	} {
		if !strings.Contains(graphJS, want) {
			t.Errorf("graph.js sans %q", want)
		}
	}
}
