package pages

import (
	"math"
	"net/url"
	"strconv"
	"strings"

	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

const (
	graphCenterX     = 500.0
	graphCenterY     = 500.0
	graphRadius      = 380.0
	graphTagRadius   = 250.0
	graphTCodeRadius = 130.0
)

// graphNodePos place un nœud du graphe dans le viewBox SVG, avec son
// détail d'inspection.
type graphNodePos struct {
	Node   kb.GraphNode
	X      float64
	Y      float64
	Detail string
}

// graphLayout place les nœuds du graphe : KB sur le cercle principal, tags
// sur un anneau intérieur, T-codes sur un anneau plus serré.
func graphLayout(graph kb.Graph, kbs []kb.KB) ([]graphNodePos, map[string]graphNodePos) {
	byID := make(map[string]kb.KB, len(kbs))
	for _, k := range kbs {
		byID[k.ID] = k
	}

	linked := map[string][]string{}
	for _, link := range graph.Links {
		if link.Kind == kb.GraphEdgeTag || link.Kind == kb.GraphEdgeTCode {
			linked[link.To] = append(linked[link.To], link.From)
		}
	}

	groups := map[kb.GraphNodeKind][]kb.GraphNode{
		kb.GraphNodeKB:    {},
		kb.GraphNodeTag:   {},
		kb.GraphNodeTCode: {},
	}
	for _, n := range graph.Nodes {
		groups[n.Kind] = append(groups[n.Kind], n)
	}

	positions := make([]graphNodePos, 0, len(graph.Nodes))
	posOf := make(map[string]graphNodePos, len(graph.Nodes))

	place := func(nodes []kb.GraphNode, radius float64, detail func(kb.GraphNode) string) {
		if len(nodes) == 0 {
			return
		}
		for i, n := range nodes {
			angle := 2 * math.Pi * float64(i) / float64(len(nodes))
			p := graphNodePos{
				Node:   n,
				X:      graphCenterX + radius*math.Cos(angle),
				Y:      graphCenterY + radius*math.Sin(angle),
				Detail: detail(n),
			}
			positions = append(positions, p)
			posOf[n.ID] = p
		}
	}

	place(groups[kb.GraphNodeKB], graphRadius, func(n kb.GraphNode) string {
		if k, ok := byID[n.ID]; ok {
			return nodeTooltip(k, n.ID)
		}
		return n.ID
	})
	place(groups[kb.GraphNodeTag], graphTagRadius, func(n kb.GraphNode) string {
		return relatedGraphDetail("Tag "+n.Label, linked[n.ID])
	})
	place(groups[kb.GraphNodeTCode], graphTCodeRadius, func(n kb.GraphNode) string {
		return relatedGraphDetail("T-code "+n.Label, linked[n.ID])
	})

	return positions, posOf
}

func relatedGraphDetail(head string, ids []string) string {
	switch len(ids) {
	case 0:
		return head
	case 1:
		return head + " — 1 KB : " + ids[0]
	default:
		return head + " — " + strconv.Itoa(len(ids)) + " KB : " + strings.Join(ids, ", ")
	}
}

// PageKBGraph affiche la vue graphe globale : barre d'outils (recherche de
// nœud, couches Tags/T-codes/Liens, zoom), canevas SVG interactif et
// inspecteur latéral (compteurs, détail, action, voisins cliquables).
func PageKBGraph(currentPath string, kbs []kb.KB) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Graphe des connaissances")),
				P(Class("page-sub"), gomponents.Text("Fiches reliées par tags partagés, T-codes et liens [[…]] explicites.")),
			),
		),
	}

	if len(kbs) == 0 {
		content = append(content,
			Div(Class("empty-state"),
				P(Class("empty-title"), gomponents.Text("Aucune KB : le graphe est vide.")),
				P(Class("empty-desc"), gomponents.Text("Créez une première fiche pour voir apparaître le réseau de connaissances.")),
				Div(Class("empty-actions"),
					A(Href("/kb/new"), Class("btn btn-primary"), gomponents.Text("Nouvelle fiche")),
					A(Href("/"), Class("btn btn-secondary"), gomponents.Text("Retour aux fiches")),
				),
			),
		)
		return layout("Graphe des KB", currentPath, content)
	}

	graph := kb.BuildGraph(kbs)
	positions, posOf := graphLayout(graph, kbs)
	tagCount, tcodeCount, linkCount := 0, 0, 0
	for _, n := range graph.Nodes {
		switch n.Kind {
		case kb.GraphNodeTag:
			tagCount++
		case kb.GraphNodeTCode:
			tcodeCount++
		}
	}
	for _, l := range graph.Links {
		if l.Kind == kb.GraphEdgeLink {
			linkCount++
		}
	}

	content = append(content,
		Div(Class("graph-page"), Data("graph-page", "1"),
			Div(Class("graph-toolbar"),
				Div(Class("search-box graph-search-box"),
					searchIconSVG(),
					Input(
						ID("graph-search"),
						Type("search"),
						AutoComplete("off"),
						Placeholder("Localiser un nœud…"),
						Class("search-input"),
						Data("graph-search", "1"),
						gomponents.Attr("aria-label", "Localiser un nœud dans le graphe"),
						gomponents.Attr("role", "combobox"),
						gomponents.Attr("aria-expanded", "false"),
						gomponents.Attr("aria-controls", "graph-suggestions"),
					),
					Div(ID("graph-suggestions"), Class("graph-suggestions"), gomponents.Attr("hidden"), Role("listbox"), gomponents.Attr("aria-label", "Nœuds correspondants")),
				),
				Div(Class("seg graph-layers"), Role("group"), gomponents.Attr("aria-label", "Couches du graphe"),
					Button(Type("button"), Class("seg-btn"), Data("graph-layer", "tag"), gomponents.Attr("aria-pressed", "true"), gomponents.Text("Tags")),
					Button(Type("button"), Class("seg-btn"), Data("graph-layer", "tcode"), gomponents.Attr("aria-pressed", "true"), gomponents.Text("T-codes")),
					Button(Type("button"), Class("seg-btn"), Data("graph-layer", "link"), gomponents.Attr("aria-pressed", "true"), gomponents.Text("Liens [[…]]")),
				),
				Div(Class("graph-zoom"), Role("group"), gomponents.Attr("aria-label", "Zoom"),
					Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("graph-zoom", "out"), gomponents.Attr("aria-label", "Zoom arrière"), gomponents.Text("−")),
					Span(ID("graph-zoom-level"), Class("graph-zoom-level mono tabular"), gomponents.Attr("aria-live", "polite"), gomponents.Text("100 %")),
					Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("graph-zoom", "in"), gomponents.Attr("aria-label", "Zoom avant"), gomponents.Text("+")),
					Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("graph-zoom", "reset"), gomponents.Text("Réinitialiser")),
				),
			),
			Div(Class("graph-layout"),
				Div(Class("graph-canvas-wrap"),
					Div(Class("graph-canvas"), ID("graph-canvas"),
						gomponents.El("svg",
							gomponents.Attr("viewBox", "0 0 1000 1000"),
							gomponents.Attr("class", "graph-svg"),
							gomponents.Attr("role", "group"),
							gomponents.Attr("aria-label", "Graphe des KB liées par tags, T-codes et liens explicites"),
							Data("graph-svg", "1"),
							gomponents.El("g", gomponents.Attr("id", "kg-viewport"), Data("graph-viewport", "1"),
								gomponents.Group(graphEdges(graph, posOf)),
								gomponents.Group(graphNodes(positions)),
							),
						),
					),
					graphLegend(),
					P(Class("graph-hint"), gomponents.Text("Un point par KB, un losange par tag partagé, un carré par T-code ; une ligne par tag porté, T-code utilisé ou lien [[…]] explicite (pointillé). Glissez pour déplacer le graphe, molette ou boutons pour zoomer.")),
				),
				graphInspector(len(kbs), tagCount, tcodeCount, linkCount),
			),
		),
	)

	return layout("Graphe des KB", currentPath, content)
}

// graphInspector : inspecteur latéral épuré (compteurs en grille sobre,
// détail du nœud sélectionné, action et voisins cliquables, remplis par
// graph.js).
func graphInspector(fiches, tags, tcodes, links int) gomponents.Node {
	stat := func(value int, label string) gomponents.Node {
		return Div(Class("stat"),
			Span(Class("stat-value mono tabular"), gomponents.Text(strconv.Itoa(value))),
			Span(Class("stat-label"), gomponents.Text(label)),
		)
	}
	return Aside(Class("graph-inspector"), ID("kg-inspection"), gomponents.Attr("aria-label", "Inspecteur du graphe"),
		H2(Class("inspector-title"), gomponents.Text("Inspecteur")),
		Div(Class("inspector-stats"),
			stat(fiches, "Fiches"),
			stat(tags, "Tags"),
			stat(tcodes, "T-codes"),
			stat(links, "Liens"),
		),
		Div(Class("inspector-detail"),
			P(Class("inspector-label"), gomponents.Text("Nœud sélectionné")),
			P(ID("graph-node-title"), Class("inspector-node-title"), gomponents.Attr("aria-live", "polite"), gomponents.Text("Aucun nœud sélectionné")),
			P(ID("graph-node-detail"), Class("inspector-node-desc"), gomponents.Text("Survolez ou sélectionnez un nœud pour afficher son détail.")),
			A(ID("graph-node-action"), Class("btn btn-secondary btn-sm"), Href("#"), gomponents.Attr("hidden"), gomponents.Text("Ouvrir la fiche")),
		),
		Div(ID("graph-neighbors"), Class("inspector-neighbors"), gomponents.Attr("hidden"),
			P(Class("inspector-label"), gomponents.Text("Voisins")),
			Ul(ID("graph-neighbor-list"), Class("neighbor-list")),
		),
		P(Class("inspector-hint"), gomponents.Text("Survolez un nœud pour surligner ses connexions. Double-cliquez une KB pour ouvrir sa fiche, un tag pour filtrer les fiches, un T-code pour lancer la recherche.")),
	)
}

// graphLegend rend la clé visuelle du graphe.
func graphLegend() gomponents.Node {
	return Div(Class("graph-legend"),
		Span(Class("legend-item"), Span(Class("legend-dot"), gomponents.Attr("aria-hidden", "true")), gomponents.Text("KB")),
		Span(Class("legend-item"), Span(Class("legend-diamond"), gomponents.Attr("aria-hidden", "true")), gomponents.Text("tag partagé")),
		Span(Class("legend-item"), Span(Class("legend-square"), gomponents.Attr("aria-hidden", "true")), gomponents.Text("T-code")),
		Span(Class("legend-item"), Span(Class("legend-line"), gomponents.Attr("aria-hidden", "true")), gomponents.Text("lien tag / T-code")),
		Span(Class("legend-item"), Span(Class("legend-line legend-line-dashed"), gomponents.Attr("aria-hidden", "true")), gomponents.Text("lien explicite [[…]]")),
	)
}

// graphEdges rend les arêtes SVG (data-a/data-b/data-edge-kind pour
// graph.js : surlignage, voisins, couches).
func graphEdges(graph kb.Graph, posOf map[string]graphNodePos) []gomponents.Node {
	var lines []gomponents.Node
	for _, link := range graph.Links {
		a, okA := posOf[link.From]
		b, okB := posOf[link.To]
		if !okA || !okB {
			continue
		}
		class := "kg-edge kg-edge-" + string(link.Kind)
		lines = append(lines,
			gomponents.El("line",
				gomponents.Attr("x1", f(a.X)), gomponents.Attr("y1", f(a.Y)),
				gomponents.Attr("x2", f(b.X)), gomponents.Attr("y2", f(b.Y)),
				gomponents.Attr("class", class),
				gomponents.Attr("data-a", link.From),
				gomponents.Attr("data-b", link.To),
				gomponents.Attr("data-edge-kind", string(link.Kind)),
				gomponents.El("title", gomponents.Text(graphEdgeTooltip(link, b))),
			),
		)
	}
	return lines
}

func graphEdgeTooltip(link kb.GraphLink, target graphNodePos) string {
	switch link.Kind {
	case kb.GraphEdgeTag:
		return "Tag " + target.Node.Label
	case kb.GraphEdgeTCode:
		return "T-code " + target.Node.Label
	default:
		return "Lien explicite"
	}
}

func graphNodes(positions []graphNodePos) []gomponents.Node {
	var nodes []gomponents.Node
	for _, p := range positions {
		switch p.Node.Kind {
		case kb.GraphNodeKB:
			nodes = append(nodes, graphKBNode(p))
		case kb.GraphNodeTag:
			nodes = append(nodes, graphTagNode(p))
		case kb.GraphNodeTCode:
			nodes = append(nodes, graphTCodeNode(p))
		}
	}
	return nodes
}

func graphKBNode(p graphNodePos) gomponents.Node {
	labelY := p.Y - 24
	if p.Y > 500 {
		labelY = p.Y + 40
	}
	href := "/kb/detail?id=" + url.QueryEscape(p.Node.ID)
	return gomponents.El("a",
		gomponents.Attr("href", href),
		gomponents.Attr("class", "kg-node kg-node-kb"),
		gomponents.Attr("data-id", p.Node.ID),
		gomponents.Attr("data-node-kind", string(kb.GraphNodeKB)),
		gomponents.Attr("data-label", p.Node.Label),
		gomponents.Attr("data-detail", p.Detail),
		gomponents.Attr("data-action-href", href),
		gomponents.Attr("data-action-label", "Ouvrir la fiche"),
		gomponents.El("title", gomponents.Text(p.Detail)),
		gomponents.El("circle",
			gomponents.Attr("cx", f(p.X)), gomponents.Attr("cy", f(p.Y)),
			gomponents.Attr("r", "20"),
			gomponents.Attr("fill", "transparent"),
		),
		gomponents.El("circle",
			gomponents.Attr("cx", f(p.X)), gomponents.Attr("cy", f(p.Y)),
			gomponents.Attr("r", "8"),
			gomponents.Attr("class", "kg-dot"),
		),
		gomponents.El("text",
			gomponents.Attr("x", f(p.X)), gomponents.Attr("y", f(labelY)),
			gomponents.Attr("text-anchor", "middle"),
			gomponents.Attr("font-size", "18"),
			gomponents.Attr("class", "kg-label"),
			gomponents.Text(p.Node.Label),
		),
	)
}

func graphTagNode(p graphNodePos) gomponents.Node {
	labelY := minorLabelY(p)
	points := f(p.X) + "," + f(p.Y-10) + " " +
		f(p.X+10) + "," + f(p.Y) + " " +
		f(p.X) + "," + f(p.Y+10) + " " +
		f(p.X-10) + "," + f(p.Y)
	return gomponents.El("g",
		gomponents.Attr("class", "kg-node kg-node-tag"),
		gomponents.Attr("data-id", p.Node.ID),
		gomponents.Attr("data-node-kind", string(kb.GraphNodeTag)),
		gomponents.Attr("data-label", p.Node.Label),
		gomponents.Attr("data-detail", p.Detail),
		gomponents.Attr("data-action-href", "/?tag="+url.QueryEscape(p.Node.Label)),
		gomponents.Attr("data-action-label", "Filtrer les fiches"),
		gomponents.Attr("role", "button"),
		gomponents.Attr("tabindex", "0"),
		gomponents.Attr("aria-label", "Sélectionner le tag "+p.Node.Label),
		gomponents.El("title", gomponents.Text(p.Detail)),
		gomponents.El("circle",
			gomponents.Attr("cx", f(p.X)), gomponents.Attr("cy", f(p.Y)),
			gomponents.Attr("r", "18"),
			gomponents.Attr("fill", "transparent"),
		),
		gomponents.El("polygon",
			gomponents.Attr("points", points),
			gomponents.Attr("class", "kg-diamond"),
		),
		gomponents.El("text",
			gomponents.Attr("x", f(p.X)), gomponents.Attr("y", f(labelY)),
			gomponents.Attr("text-anchor", "middle"),
			gomponents.Attr("font-size", "14"),
			gomponents.Attr("class", "kg-label"),
			gomponents.Text(p.Node.Label),
		),
	)
}

func graphTCodeNode(p graphNodePos) gomponents.Node {
	labelY := minorLabelY(p)
	return gomponents.El("g",
		gomponents.Attr("class", "kg-node kg-node-tcode"),
		gomponents.Attr("data-id", p.Node.ID),
		gomponents.Attr("data-node-kind", string(kb.GraphNodeTCode)),
		gomponents.Attr("data-label", p.Node.Label),
		gomponents.Attr("data-detail", p.Detail),
		gomponents.Attr("data-action-href", "/kb/search?q="+url.QueryEscape(p.Node.Label)),
		gomponents.Attr("data-action-label", "Rechercher les fiches"),
		gomponents.Attr("role", "button"),
		gomponents.Attr("tabindex", "0"),
		gomponents.Attr("aria-label", "Sélectionner le T-code "+p.Node.Label),
		gomponents.El("title", gomponents.Text(p.Detail)),
		gomponents.El("circle",
			gomponents.Attr("cx", f(p.X)), gomponents.Attr("cy", f(p.Y)),
			gomponents.Attr("r", "18"),
			gomponents.Attr("fill", "transparent"),
		),
		gomponents.El("rect",
			gomponents.Attr("x", f(p.X-8)), gomponents.Attr("y", f(p.Y-8)),
			gomponents.Attr("width", "16"), gomponents.Attr("height", "16"),
			gomponents.Attr("class", "kg-square"),
		),
		gomponents.El("text",
			gomponents.Attr("x", f(p.X)), gomponents.Attr("y", f(labelY)),
			gomponents.Attr("text-anchor", "middle"),
			gomponents.Attr("font-size", "14"),
			gomponents.Attr("class", "kg-label"),
			gomponents.Text(p.Node.Label),
		),
	)
}

func minorLabelY(p graphNodePos) float64 {
	if p.Y > 500 {
		return p.Y + 26
	}
	return p.Y - 16
}

// nodeTooltip construit le tooltip d'une KB : ID, erreur, tags.
func nodeTooltip(k kb.KB, id string) string {
	msg := firstLine(k.Erreur)
	tags := "aucun tag"
	if len(k.Tags) > 0 {
		tags = "tags : " + strings.Join(k.Tags, ", ")
	}
	if msg == "" {
		return id + " (" + tags + ")"
	}
	return id + " — " + msg + " (" + tags + ")"
}

// f formate une coordonnée flottante pour un attribut SVG.
func f(v float64) string {
	return strconv.FormatFloat(v, 'f', 1, 64)
}
