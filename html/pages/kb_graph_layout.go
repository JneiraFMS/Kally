package pages

import (
	"hash/fnv"
	"math"
	"sort"

	kb "grz/internal/domain/kb"
)

const (
	graphCenterX       = 500.0
	graphCenterY       = 500.0
	graphViewSize      = 1000.0
	graphPadding       = 70.0
	graphGoldenAngle   = 2.399963229728653
	graphNodeClearance = 16.0
)

// graphNodePos place un nœud du graphe dans le viewBox SVG, avec son
// détail d'inspection, sa taille (rayon du point ou demi-diagonale/côté) et
// son degré (nombre d'arêtes).
type graphNodePos struct {
	Node   kb.GraphNode
	X      float64
	Y      float64
	Extent float64
	Degree int
	Major  bool
	Detail string
}

// graphLayout place les nœuds du graphe selon un layout force-directed
// déterministe : répulsion entre tous les nœuds, attraction le long des
// arêtes (tags, T-codes, liens [[…]] explicites), gravité vers le centre et
// résolution des collisions. Deux appels sur le même graphe produisent
// exactement les mêmes positions (aucun aléa non seedé).
func graphLayout(graph kb.Graph, kbs []kb.KB) ([]graphNodePos, map[string]graphNodePos) {
	byID := make(map[string]kb.KB, len(kbs))
	for _, k := range kbs {
		byID[k.ID] = k
	}

	degree := graphDegrees(graph)
	major := graphMajorIDs(graph.Nodes, degree)
	linked := graphLinkedIDs(graph)

	positions := make([]graphNodePos, len(graph.Nodes))
	extents := make([]float64, len(graph.Nodes))
	for i, n := range graph.Nodes {
		extent := graphNodeExtent(n.Kind, degree[n.ID])
		extents[i] = extent
		detail := n.ID
		switch n.Kind {
		case kb.GraphNodeKB:
			if k, ok := byID[n.ID]; ok {
				detail = nodeTooltip(k, n.ID)
			}
		case kb.GraphNodeTag:
			detail = relatedGraphDetail("Tag "+n.Label, linked[n.ID])
		case kb.GraphNodeTCode:
			detail = relatedGraphDetail("T-code "+n.Label, linked[n.ID])
		}
		positions[i] = graphNodePos{
			Node:   n,
			Extent: extent,
			Degree: degree[n.ID],
			Major:  major[n.ID],
			Detail: detail,
		}
	}

	coords := simulateGraphLayout(graph.Nodes, graph.Links, extents)
	posOf := make(map[string]graphNodePos, len(graph.Nodes))
	for i := range positions {
		if i < len(coords) {
			positions[i].X = coords[i].X
			positions[i].Y = coords[i].Y
		}
		posOf[positions[i].Node.ID] = positions[i]
	}
	return positions, posOf
}

func graphDegrees(graph kb.Graph) map[string]int {
	degree := make(map[string]int, len(graph.Nodes))
	for _, link := range graph.Links {
		degree[link.From]++
		degree[link.To]++
	}
	return degree
}

// graphMajorIDs désigne les nœuds dont le libellé reste visible au zoom
// d'ensemble : les plus connectés (degré >= 4), dans la limite d'un douzième
// des nœuds (au moins quatre).
func graphMajorIDs(nodes []kb.GraphNode, degree map[string]int) map[string]bool {
	major := make(map[string]bool)
	if len(nodes) == 0 {
		return major
	}
	ids := make([]string, 0, len(nodes))
	for _, n := range nodes {
		ids = append(ids, n.ID)
	}
	sort.SliceStable(ids, func(i, j int) bool {
		di, dj := degree[ids[i]], degree[ids[j]]
		if di != dj {
			return di > dj
		}
		return ids[i] < ids[j]
	})
	limit := len(nodes) / 12
	if limit < 4 {
		limit = 4
	}
	if limit > len(nodes) {
		limit = len(nodes)
	}
	for i := 0; i < limit; i++ {
		if degree[ids[i]] >= 4 {
			major[ids[i]] = true
		}
	}
	return major
}

func graphLinkedIDs(graph kb.Graph) map[string][]string {
	linked := make(map[string][]string)
	for _, link := range graph.Links {
		if link.Kind == kb.GraphEdgeTag || link.Kind == kb.GraphEdgeTCode {
			linked[link.To] = append(linked[link.To], link.From)
		}
	}
	return linked
}

// graphNodeExtent calcule la taille visuelle d'un nœud selon son degré :
// les fiches très liées et les tags très portés grossissent légèrement.
func graphNodeExtent(kind kb.GraphNodeKind, degree int) float64 {
	root := math.Sqrt(float64(degree))
	switch kind {
	case kb.GraphNodeKB:
		return math.Min(11.5, 6+1.1*root)
	case kb.GraphNodeTag:
		return math.Min(14, 8+0.9*root)
	default:
		return math.Min(11, 7+0.7*root)
	}
}

type graphCoord struct {
	X float64
	Y float64
}

type graphForceEdge struct {
	a, b   int
	weight float64
}

func simulateGraphLayout(nodes []kb.GraphNode, links []kb.GraphLink, extents []float64) []graphCoord {
	n := len(nodes)
	if n == 0 {
		return nil
	}
	if n == 1 {
		return []graphCoord{{X: graphCenterX, Y: graphCenterY}}
	}

	index := make(map[string]int, n)
	for i, node := range nodes {
		index[node.ID] = i
	}
	edges := make([]graphForceEdge, 0, len(links))
	for _, link := range links {
		a, okA := index[link.From]
		b, okB := index[link.To]
		if !okA || !okB || a == b {
			continue
		}
		weight := 1.0
		if link.Kind == kb.GraphEdgeLink {
			weight = 0.85
		}
		edges = append(edges, graphForceEdge{a: a, b: b, weight: weight})
	}

	x := make([]float64, n)
	y := make([]float64, n)
	for i, node := range nodes {
		frac := float64(i) / float64(n-1)
		angle := float64(i)*graphGoldenAngle + (graphHash01(node.ID+"#angle")-0.5)*0.8
		radius := 30 + 330*math.Sqrt(frac)
		x[i] = graphCenterX + radius*math.Cos(angle)
		y[i] = graphCenterY + radius*math.Sin(angle)
	}

	const area = 820.0 * 820.0
	k := 0.75 * math.Sqrt(area/float64(n))
	iterations := 320
	if n > 220 {
		iterations = 200
	}
	if n > 500 {
		iterations = 120
	}

	fx := make([]float64, n)
	fy := make([]float64, n)
	for iter := 0; iter < iterations; iter++ {
		for i := range fx {
			fx[i] = 0
			fy[i] = 0
		}
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				dx := x[i] - x[j]
				dy := y[i] - y[j]
				d := math.Hypot(dx, dy)
				if d < 0.01 {
					angle := float64(i*37+j*11) * 0.7
					dx, dy = math.Cos(angle)*0.01, math.Sin(angle)*0.01
					d = 0.01
				}
				ux, uy := dx/d, dy/d
				rep := k * k / d
				if rep > 400 {
					rep = 400
				}
				fx[i] += ux * rep
				fy[i] += uy * rep
				fx[j] -= ux * rep
				fy[j] -= uy * rep
				minDist := extents[i] + extents[j] + graphNodeClearance
				if d < minDist {
					push := (minDist - d) * 0.5
					fx[i] += ux * push
					fy[i] += uy * push
					fx[j] -= ux * push
					fy[j] -= uy * push
				}
			}
		}
		for _, e := range edges {
			dx := x[e.b] - x[e.a]
			dy := y[e.b] - y[e.a]
			d := math.Hypot(dx, dy)
			if d < 0.01 {
				d = 0.01
			}
			ux, uy := dx/d, dy/d
			att := d * d / k * e.weight
			if att > 260 {
				att = 260
			}
			fx[e.a] += ux * att
			fy[e.a] += uy * att
			fx[e.b] -= ux * att
			fy[e.b] -= uy * att
		}
		progress := float64(iter) / float64(iterations)
		temp := 110 * math.Pow(0.02, progress)
		for i := 0; i < n; i++ {
			fx[i] += (graphCenterX - x[i]) * 0.04
			fy[i] += (graphCenterY - y[i]) * 0.04
			disp := math.Hypot(fx[i], fy[i])
			if disp > 0 {
				step := math.Min(disp, temp)
				x[i] += fx[i] / disp * step
				y[i] += fy[i] / disp * step
			}
		}
	}

	// La simulation laisse le graphe s'étendre librement ; on le recadre
	// ensuite dans le viewBox (sans jamais le coincer sur les bords pendant
	// la dynamique, ce qui produisait des nœuds alignés en anneau).
	fitGraphToViewBox(x, y, extents)
	resolveGraphCollisions(x, y, extents)

	out := make([]graphCoord, n)
	for i := range x {
		out[i] = graphCoord{X: x[i], Y: y[i]}
	}
	return out
}

// fitGraphToViewBox recentre et met à l'échelle homothétique le nuage de
// nœuds pour qu'il occupe le viewBox avec une marge régulière. L'agrandissement
// est plafonné pour qu'un petit graphe ne soit pas étiré artificiellement.
func fitGraphToViewBox(x, y, extents []float64) {
	if len(x) == 0 {
		return
	}
	minX, maxX := math.Inf(1), math.Inf(-1)
	minY, maxY := math.Inf(1), math.Inf(-1)
	for i := range x {
		minX = math.Min(minX, x[i]-extents[i])
		maxX = math.Max(maxX, x[i]+extents[i])
		minY = math.Min(minY, y[i]-extents[i])
		maxY = math.Max(maxY, y[i]+extents[i])
	}
	avail := graphViewSize - 2*graphPadding
	width := maxX - minX
	height := maxY - minY
	scale := 1.0
	if width > 0 && height > 0 {
		scale = math.Min(avail/width, avail/height)
	}
	if scale > 1.35 {
		scale = 1.35
	}
	cx := (minX + maxX) / 2
	cy := (minY + maxY) / 2
	for i := range x {
		x[i] = graphCenterX + (x[i]-cx)*scale
		y[i] = graphCenterY + (y[i]-cy)*scale
	}
}

// resolveGraphCollisions écarte les nœuds qui se chevauchent encore après la
// simulation, sans dépasser le cadre du viewBox.
func resolveGraphCollisions(x, y, extents []float64) {
	n := len(x)
	for pass := 0; pass < 60; pass++ {
		moved := false
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				dx := x[i] - x[j]
				dy := y[i] - y[j]
				d := math.Hypot(dx, dy)
				minDist := extents[i] + extents[j] + graphNodeClearance
				if d >= minDist {
					continue
				}
				if d < 0.01 {
					angle := float64(i*37+j*11) * 0.7
					dx, dy, d = math.Cos(angle), math.Sin(angle), 1
				}
				ux, uy := dx/d, dy/d
				push := (minDist - d) / 2
				x[i] += ux * push
				y[i] += uy * push
				x[j] -= ux * push
				y[j] -= uy * push
				x[i] = clampGraph(x[i], graphPadding, graphViewSize-graphPadding)
				x[j] = clampGraph(x[j], graphPadding, graphViewSize-graphPadding)
				y[i] = clampGraph(y[i], graphPadding, graphViewSize-graphPadding)
				y[j] = clampGraph(y[j], graphPadding, graphViewSize-graphPadding)
				moved = true
			}
		}
		if !moved {
			break
		}
	}
}

func clampGraph(v, min, max float64) float64 {
	if v < min {
		return min
	}
	if v > max {
		return max
	}
	return v
}

// graphHash01 produit un flottant déterministe dans [0, 1) à partir d'une
// chaîne (FNV-1a), utilisé pour casser la symétrie initiale du layout.
func graphHash01(s string) float64 {
	h := fnv.New64a()
	if _, err := h.Write([]byte(s)); err != nil {
		return 0.5
	}
	return float64(h.Sum64()%1_000_003) / 1_000_003.0
}
