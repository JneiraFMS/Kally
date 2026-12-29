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

// graphCSS : styles SVG — survol de nœud discret (le libellé s'éclaircit,
// le point/les formes grandissent doucement), arêtes liées accentuées en
// cyan (kg-hot) quand le pointeur survole ou sélectionne un nœud, transitions
// coupées si l'utilisateur préfère les animations réduites. Couleurs via
// var(--g-*) : le même SVG se colore selon le thème actif (dark par défaut /
// [data-theme=light]). Les attributs de présentation SVG ne supportant pas
// var(), toutes les couleurs passent par ces classes CSS.
const graphCSS = `.kg-edge {
	stroke: var(--g-sep);
	stroke-opacity: 0.6;
	stroke-width: 1;
	stroke-linecap: round;
}
.kg-edge-link {
	stroke: var(--g-positive);
	stroke-opacity: 0.9;
	stroke-width: 1.6;
	stroke-dasharray: 6 4;
}
.kg-dot { fill: var(--g-cyan); }
.kg-diamond { fill: var(--g-positive); }
.kg-square { fill: var(--g-warning); }
.kg-label {
	fill: var(--g-text);
	paint-order: stroke;
	stroke: var(--g-bg);
	stroke-width: 6;
	stroke-linejoin: round;
}
.kg-node circle,
.kg-node polygon,
.kg-node rect {
	transform-box: fill-box;
	transform-origin: center;
	transition: transform 150ms ease;
}
.kg-node { cursor: pointer; }
.kg-node:hover circle,
.kg-node:hover polygon,
.kg-node:hover rect { transform: scale(1.35); }
.kg-node:hover .kg-label { fill: var(--g-hi); }
.kg-node:focus-visible { outline: none; }
.kg-node:focus-visible .kg-dot,
.kg-node:focus-visible .kg-diamond,
.kg-node:focus-visible .kg-square {
	stroke: var(--g-cyan);
	stroke-width: 2;
}
.kg-hidden { display: none; }
.kg-hot {
	stroke: var(--g-cyan) !important;
	stroke-opacity: 1 !important;
	stroke-width: 2.5 !important;
}
@media (prefers-reduced-motion: reduce) {
	.kg-node circle,
	.kg-node polygon,
	.kg-node rect { transition: none; }
}`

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

// graphScript : surlignage des arêtes du nœud survolé/sélectionné,
// inspection du nœud dans le panneau aria-live, filtres Tags/T-codes et zoom
// du viewport. Les contrôles sont masqués sans JavaScript (classe hidden) et
// révélés par ce script.
const graphScript = `/* kg-highlight-js : inspection, filtres, zoom et surlignage */
(function () {
"use strict";
var svg = document.querySelector("svg[data-kg-graph]");
if (!svg) return;
var lines = svg.querySelectorAll("line[data-a]");
var nodes = svg.querySelectorAll(".kg-node");
var viewport = svg.querySelector("#kg-viewport");
var detail = document.getElementById("kg-inspection-detail");
var defaultDetail = detail ? (detail.getAttribute("data-kg-default") || detail.textContent) : "";
var selectedId = "";

function setHot(id, on) {
	for (var i = 0; i < lines.length; i++) {
		var l = lines[i];
		if (l.getAttribute("data-a") === id || l.getAttribute("data-b") === id) {
			l.classList.toggle("kg-hot", on);
		}
	}
}

function nodeFor(id) {
	for (var i = 0; i < nodes.length; i++) {
		if (nodes[i].getAttribute("data-id") === id) return nodes[i];
	}
	return null;
}

function showDetail(node) {
	if (!detail || !node) return;
	detail.textContent = node.getAttribute("data-detail") || node.getAttribute("data-label") || "";
}

function applySelection() {
	for (var i = 0; i < lines.length; i++) lines[i].classList.remove("kg-hot");
	if (!selectedId) {
		if (detail) detail.textContent = defaultDetail;
		return;
	}
	setHot(selectedId, true);
	var sel = nodeFor(selectedId);
	if (sel) showDetail(sel);
}

function selectNode(id) {
	selectedId = selectedId === id ? "" : id;
	applySelection();
}

for (var i = 0; i < nodes.length; i++) {
	(function (node) {
		var id = node.getAttribute("data-id");
		var kind = node.getAttribute("data-node-kind");
		node.addEventListener("mouseenter", function () { setHot(id, true); showDetail(node); });
		node.addEventListener("mouseleave", function () {
			if (selectedId === id) return;
			setHot(id, false);
			if (selectedId) applySelection();
			else if (detail) detail.textContent = defaultDetail;
		});
		node.addEventListener("focus", function () { setHot(id, true); showDetail(node); });
		node.addEventListener("blur", function () {
			if (selectedId === id) return;
			setHot(id, false);
			if (selectedId) applySelection();
			else if (detail) detail.textContent = defaultDetail;
		});
		if (kind !== "tag" && kind !== "tcode") return;
		node.addEventListener("click", function (event) {
			event.preventDefault();
			selectNode(id);
			if (selectedId === id) showDetail(node);
		});
		node.addEventListener("keydown", function (event) {
			if (event.key !== "Enter" && event.key !== " ") return;
			event.preventDefault();
			selectNode(id);
			if (selectedId === id) showDetail(node);
		});
	})(nodes[i]);
}

var controls = document.getElementById("kg-controls");
if (controls) controls.classList.remove("hidden");

var toggles = document.querySelectorAll("[data-kg-toggle]");
function applyFilter(kind, visible) {
	var i;
	for (i = 0; i < nodes.length; i++) {
		if (nodes[i].getAttribute("data-node-kind") === kind) nodes[i].classList.toggle("kg-hidden", !visible);
	}
	for (i = 0; i < lines.length; i++) {
		if (lines[i].getAttribute("data-edge-kind") === kind) lines[i].classList.toggle("kg-hidden", !visible);
	}
}
for (var t = 0; t < toggles.length; t++) {
	(function (btn) {
		btn.addEventListener("click", function () {
			var pressed = btn.getAttribute("aria-pressed") === "true";
			btn.setAttribute("aria-pressed", pressed ? "false" : "true");
			applyFilter(btn.getAttribute("data-kg-toggle"), !pressed);
		});
	})(toggles[t]);
}

var zoom = 1;
function applyZoom() {
	if (!viewport) return;
	var z = Math.round(zoom * 100) / 100;
	viewport.setAttribute("transform", "translate(500 500) scale(" + z + ") translate(-500 -500)");
}
var zoomBtns = document.querySelectorAll("[data-kg-zoom]");
for (var z = 0; z < zoomBtns.length; z++) {
	(function (btn) {
		btn.addEventListener("click", function () {
			var action = btn.getAttribute("data-kg-zoom");
			if (action === "in") zoom = Math.min(3, zoom + 0.25);
			else if (action === "out") zoom = Math.max(0.5, zoom - 0.25);
			else zoom = 1;
			applyZoom();
		});
	})(zoomBtns[z]);
}
})();`

// graphLayout place les nœuds du graphe : les KB sur le cercle principal
// (mêmes coordonnées qu'avant), les tags sur un anneau intérieur, les
// T-codes sur un anneau plus serré. Le détail d'inspection est calculé une
// fois côté serveur (les IDs connus et les voisins du nœud).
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

// PageKBGraph affiche la vue graphe globale : nœuds KB (point), Tag
// (losange) et T-code (carré), arêtes KB–Tag, KB–T-code et liens explicites
// [[...]] (pointillés), sans librairie externe (SVG inline). Un panneau
// « Inspection du graphe » expose compteurs, aide et détail du nœud
// survolé/sélectionné ; les contrôles (filtres Tags/T-codes, zoom) sont
// masqués sans JavaScript et révélés par le script.
func PageKBGraph(currentPath string, kbs []kb.KB) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("max-w-[1600px] mx-auto px-6 py-8 flex items-center justify-between"),
			H1(Class("text-2xl font-semibold tracking-tight text-g-hi"), gomponents.Text("Graphe des KB")),
			A(Href("/"),
				Class("nord-btn-secondary"),
				gomponents.Text("Retour"),
			),
		),
	}

	if len(kbs) == 0 {
		content = append(content,
			Div(Class("max-w-[1600px] mx-auto px-6 pb-8"),
				Div(Class("nord-surface p-8 text-center space-y-3"),
					P(Class("text-g-text"), gomponents.Text("Aucune KB : le graphe est vide.")),
					Div(Class("flex items-center justify-center gap-2 flex-wrap"),
						A(Href("/kb/new"), Class("nord-btn-primary"), gomponents.Text("Créer une KB")),
						A(Href("/"), Class("nord-btn-secondary"), gomponents.Text("Retour à l'accueil")),
					),
				),
			),
		)
		return layout("Graphe des KB", currentPath, content)
	}

	graph := kb.BuildGraph(kbs)
	positions, posOf := graphLayout(graph, kbs)

	content = append(content,
		Div(Class("max-w-[1600px] mx-auto px-6 pb-8 space-y-4"),
			graphControls(),
			Div(Class("grid gap-4 lg:grid-cols-[minmax(0,1fr)_20rem] items-start"),
				Div(Class("space-y-3 min-w-0"),
					Div(Class("nord-surface p-6"),
						gomponents.El("svg",
							gomponents.Attr("viewBox", "0 0 1000 1000"),
							// w-full h-auto : le graphe s'adapte à la largeur
							// disponible, sans défilement horizontal du conteneur.
							gomponents.Attr("class", "w-full h-auto"),
							gomponents.Attr("role", "group"),
							gomponents.Attr("aria-label", "Graphe des KB liées par tags, T-codes et liens explicites"),
							gomponents.Attr("data-kg-graph", "1"),
							gomponents.El("style", gomponents.Raw(graphCSS)),
							gomponents.El("g", gomponents.Attr("id", "kg-viewport"),
								// Arêtes (derrière les nœuds), liées à leurs
								// extrémités via data-a/data-b pour le surlignage.
								gomponents.Group(graphEdges(graph, posOf)),
								// Nœuds cliquables + libellés + tooltips
								gomponents.Group(graphNodes(positions)),
							),
						),
					),
					graphLegend(),
					P(Class("text-xs text-g-text"),
						gomponents.Text("Un point par KB, un losange par tag partagé, un carré par T-code ; une ligne par tag porté, T-code utilisé ou lien [[…]] explicite (pointillé). Survolez ou sélectionnez un nœud pour suivre ses liens ; cliquez une KB pour ouvrir sa fiche."),
					),
				),
				graphInspectionPanel(graph, kbs),
			),
			// Inspection, surlignage, filtres et zoom (dégradation douce sans JS)
			gomponents.El("script", gomponents.Raw(graphScript)),
		),
	)

	return layout("Graphe des KB", currentPath, content)
}

// graphControls rend la barre de contrôles du graphe : bascules Tags /
// T-codes et zoom. Le conteneur porte la classe hidden (masqué sans
// JavaScript) que le script retire au démarrage.
func graphControls() gomponents.Node {
	toggle := func(kind, label string) gomponents.Node {
		return Button(Type("button"),
			Class("nord-btn-secondary text-xs"),
			Data("kg-toggle", kind),
			gomponents.Attr("aria-pressed", "true"),
			gomponents.Text(label),
		)
	}
	return Div(ID("kg-controls"), Class("hidden"),
		Div(Class("flex flex-wrap items-center gap-2"),
			Span(Class("text-xs text-g-text"), gomponents.Text("Afficher :")),
			toggle("tag", "Tags"),
			toggle("tcode", "T-codes"),
			Div(Class("ml-auto flex items-center gap-1"),
				Button(Type("button"),
					Class("nord-btn-secondary text-xs"),
					Data("kg-zoom", "out"),
					gomponents.Attr("aria-label", "Zoom arrière"),
					gomponents.Text("−"),
				),
				Button(Type("button"),
					Class("nord-btn-secondary text-xs"),
					Data("kg-zoom", "in"),
					gomponents.Attr("aria-label", "Zoom avant"),
					gomponents.Text("+"),
				),
				Button(Type("button"),
					Class("nord-btn-secondary text-xs"),
					Data("kg-zoom", "reset"),
					gomponents.Text("Réinitialiser"),
				),
			),
		),
	)
}

// graphInspectionIcon est le repère visuel du panneau d'inspection
// (réticule décoratif, masqué aux technologies d'assistance).
func graphInspectionIcon() gomponents.Node {
	return gomponents.El("svg",
		Class("w-4 h-4"),
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.Attr("stroke-linejoin", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "3")),
		gomponents.El("path", gomponents.Attr("d", "M12 2v4M12 18v4M2 12h4M18 12h4")),
	)
}

// graphStat rend un compteur du panneau d'inspection : valeur mono
// tabular-nums et libellé accordé.
func graphStat(value int, label string) gomponents.Node {
	return Div(Class("kg-stat"),
		Span(Class("kg-stat-value"), gomponents.Text(strconv.Itoa(value))),
		Span(Class("kg-stat-label"), gomponents.Text(label)),
	)
}

// graphInspectionPanel résume le graphe et accueille le détail du nœud
// survolé/sélectionné (aria-live pour les lecteurs d'écran).
func graphInspectionPanel(graph kb.Graph, kbs []kb.KB) gomponents.Node {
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
	defaultDetail := "Survolez ou sélectionnez un nœud pour afficher son détail."
	return Div(ID("kg-inspection"), Class("kg-inspection"),
		Div(Class("flex items-center gap-3"),
			Span(Class("kg-inspection-mark"), gomponents.Attr("aria-hidden", "true"), graphInspectionIcon()),
			H2(Class("text-sm font-semibold tracking-tight text-g-hi"),
				gomponents.Text("Inspection du graphe")),
		),
		Div(Class("kg-stats"), Data("kg-stats", "1"),
			graphStat(len(kbs), countLabel(len(kbs), "KB", "KB")),
			graphStat(tagCount, countLabel(tagCount, "tag", "tags")),
			graphStat(tcodeCount, countLabel(tcodeCount, "T-code", "T-codes")),
			graphStat(linkCount, countLabel(linkCount, "lien", "liens")),
		),
		P(Class("text-xs leading-relaxed text-g-text"),
			gomponents.Text("Survolez ou sélectionnez un nœud : son détail s'affiche ici. Cliquez une KB pour ouvrir sa fiche ; cliquez un tag ou un T-code pour le sélectionner."),
		),
		Div(Class("kg-readout"),
			P(Class("kg-readout-label"), gomponents.Text("Nœud inspecté")),
			P(ID("kg-inspection-detail"),
				Class("text-sm text-g-hi min-h-[1.5rem] break-words"),
				gomponents.Attr("aria-live", "polite"),
				Data("kg-default", defaultDetail),
				gomponents.Text(defaultDetail),
			),
		),
	)
}

// graphLegend rend la clé visuelle du graphe : point KB, losange tag,
// carré T-code, filet neutre et filet pointillé de lien explicite.
func graphLegend() gomponents.Node {
	return Div(Class("flex flex-wrap items-center gap-4 text-xs text-g-text"),
		Span(Class("inline-flex items-center gap-1.5"),
			Span(Class("inline-block w-2 h-2 rounded-full bg-g-cyan"), gomponents.Attr("aria-hidden", "true")),
			gomponents.Text("KB"),
		),
		Span(Class("inline-flex items-center gap-1.5"),
			Span(Class("inline-block w-2.5 h-2.5 rotate-45 bg-g-positive"), gomponents.Attr("aria-hidden", "true")),
			gomponents.Text("tag partagé"),
		),
		Span(Class("inline-flex items-center gap-1.5"),
			Span(Class("inline-block w-2.5 h-2.5 bg-g-warning"), gomponents.Attr("aria-hidden", "true")),
			gomponents.Text("T-code"),
		),
		Span(Class("inline-flex items-center gap-1.5"),
			Span(Class("inline-block w-4 border-t border-g-border"), gomponents.Attr("aria-hidden", "true")),
			gomponents.Text("lien tag / T-code"),
		),
		Span(Class("inline-flex items-center gap-1.5"),
			Span(Class("inline-block w-4 border-t-2 border-dashed border-g-positive"), gomponents.Attr("aria-hidden", "true")),
			gomponents.Text("lien explicite [[…]]"),
		),
	)
}

// graphEdges rend une ligne SVG discrète par arête du graphe : KB–Tag,
// KB–T-code (filet neutre) ou lien explicite KB–KB (pointillé accentué),
// avec tooltip natif. data-edge-kind alimente les filtres, data-a/data-b le
// surlignage au survol/sélection.
func graphEdges(graph kb.Graph, posOf map[string]graphNodePos) []gomponents.Node {
	var lines []gomponents.Node
	for _, link := range graph.Links {
		a, okA := posOf[link.From]
		b, okB := posOf[link.To]
		if !okA || !okB {
			continue
		}
		class := "kg-edge"
		if link.Kind == kb.GraphEdgeLink {
			class += " kg-edge-link"
		}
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

// graphNodes rend chaque nœud du graphe : les KB en point cliquable (lien
// vers la fiche), les tags en losange et les T-codes en carré (sélection
// pour l'inspection). Chaque forme a une zone de clic élargie (cercle
// transparent), un libellé avec halo et un tooltip natif.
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
	if p.Y > 500 { // moitié basse : libellé sous le point
		labelY = p.Y + 40
	}
	return gomponents.El("a",
		gomponents.Attr("href", "/kb/detail?id="+url.QueryEscape(p.Node.ID)),
		gomponents.Attr("class", "kg-node kg-node-kb"),
		gomponents.Attr("data-id", p.Node.ID),
		gomponents.Attr("data-node-kind", string(kb.GraphNodeKB)),
		gomponents.Attr("data-label", p.Node.Label),
		gomponents.Attr("data-detail", p.Detail),
		gomponents.El("title", gomponents.Text(p.Detail)),
		// Zone de clic élargie (transparente, tactile inclus)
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
			gomponents.Attr("font-family", "ui-monospace, monospace"),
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
		gomponents.Attr("role", "button"),
		gomponents.Attr("tabindex", "0"),
		gomponents.Attr("aria-label", "Inspecter le tag "+p.Node.Label),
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
			gomponents.Attr("font-family", "ui-monospace, monospace"),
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
		gomponents.Attr("role", "button"),
		gomponents.Attr("tabindex", "0"),
		gomponents.Attr("aria-label", "Inspecter le T-code "+p.Node.Label),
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
			gomponents.Attr("font-family", "ui-monospace, monospace"),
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
