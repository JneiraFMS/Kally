package kb

import (
	"slices"
	"strings"
)

// GraphNodeKind distingue les trois familles de nœuds du graphe global.
type GraphNodeKind string

const (
	// GraphNodeKB est un point : une fiche KB.
	GraphNodeKB GraphNodeKind = "kb"
	// GraphNodeTag est un losange : un tag porté par une ou plusieurs KB.
	GraphNodeTag GraphNodeKind = "tag"
	// GraphNodeTCode est un carré : une transaction SAP citée par une KB.
	GraphNodeTCode GraphNodeKind = "tcode"
)

// GraphNode est un nœud du graphe global. ID est stable et unique par
// famille (ID brut pour une KB, « tag:… » pour un tag, « tcode:… » pour un
// T-code) ; Label est le texte affiché.
type GraphNode struct {
	ID    string
	Kind  GraphNodeKind
	Label string
}

// GraphEdgeKind distingue les relations entre nœuds du graphe global.
type GraphEdgeKind string

const (
	// GraphEdgeTag relie une KB à un tag qu'elle porte.
	GraphEdgeTag GraphEdgeKind = "tag"
	// GraphEdgeTCode relie une KB à un T-code cité dans ses Notes/Résolution.
	GraphEdgeTCode GraphEdgeKind = "tcode"
	// GraphEdgeLink relie deux KB par un lien wiki explicite [[...]].
	GraphEdgeLink GraphEdgeKind = "link"
)

// GraphLink est une arête orientée d'affichage (From → To) du graphe global.
type GraphLink struct {
	From string
	To   string
	Kind GraphEdgeKind
}

// Graph est le résultat de BuildGraph : nœuds puis arêtes, déterministes.
type Graph struct {
	Nodes []GraphNode
	Links []GraphLink
}

// BuildGraph construit la topologie du graphe global : nœuds KB/Tag/T-code,
// arêtes KB–Tag, KB–T-code et liens [[...]] explicites entre KB existantes.
// Les tags partagés ne créent plus d'arête directe KB–KB (ils passent par
// leur nœud Tag). Le résultat est trié (nœuds par famille puis ID/label,
// arêtes par extrémités) pour un affichage déterministe.
func BuildGraph(kbs []KB) Graph {
	tagIDs := map[string]GraphNode{}
	tcodeIDs := map[string]GraphNode{}
	seenLinks := map[GraphLink]bool{}
	links := []GraphLink{}

	addLink := func(link GraphLink) {
		if seenLinks[link] {
			return
		}
		seenLinks[link] = true
		links = append(links, link)
	}

	for _, k := range kbs {
		tagSet := make(map[string]bool, len(k.Tags))
		for _, tag := range k.Tags {
			if tag == "" {
				continue
			}
			tagSet[strings.ToLower(tag)] = true
			id := "tag:" + tag
			tagIDs[id] = GraphNode{ID: id, Kind: GraphNodeTag, Label: tag}
			addLink(GraphLink{From: k.ID, To: id, Kind: GraphEdgeTag})
		}
		for _, code := range KBTCodes(k) {
			// Doublon tag/T-code sur une même fiche (ex. tag « mm01 » et
			// T-code « MM01 ») : le tag porte déjà le lien, pas de second
			// nœud T-code ni d'arête en double.
			if tagSet[strings.ToLower(code)] {
				continue
			}
			id := "tcode:" + code
			tcodeIDs[id] = GraphNode{ID: id, Kind: GraphNodeTCode, Label: code}
			addLink(GraphLink{From: k.ID, To: id, Kind: GraphEdgeTCode})
		}
	}

	for _, edge := range LinkEdges(kbs) {
		addLink(GraphLink{From: edge.A, To: edge.B, Kind: GraphEdgeLink})
	}

	kbNodes := make([]GraphNode, 0, len(kbs))
	seenKB := map[string]bool{}
	for _, k := range kbs {
		if seenKB[k.ID] {
			continue
		}
		seenKB[k.ID] = true
		kbNodes = append(kbNodes, GraphNode{ID: k.ID, Kind: GraphNodeKB, Label: k.ID})
	}
	slices.SortFunc(kbNodes, func(a, b GraphNode) int {
		return strings.Compare(a.ID, b.ID)
	})

	tagNodes := make([]GraphNode, 0, len(tagIDs))
	for _, n := range tagIDs {
		tagNodes = append(tagNodes, n)
	}
	slices.SortFunc(tagNodes, func(a, b GraphNode) int {
		return strings.Compare(a.ID, b.ID)
	})

	tcodeNodes := make([]GraphNode, 0, len(tcodeIDs))
	for _, n := range tcodeIDs {
		tcodeNodes = append(tcodeNodes, n)
	}
	slices.SortFunc(tcodeNodes, func(a, b GraphNode) int {
		return strings.Compare(a.ID, b.ID)
	})

	nodes := make([]GraphNode, 0, len(kbNodes)+len(tagNodes)+len(tcodeNodes))
	nodes = append(nodes, kbNodes...)
	nodes = append(nodes, tagNodes...)
	nodes = append(nodes, tcodeNodes...)

	slices.SortFunc(links, func(a, b GraphLink) int {
		if a.From != b.From {
			return strings.Compare(a.From, b.From)
		}
		if a.To != b.To {
			return strings.Compare(a.To, b.To)
		}
		return strings.Compare(string(a.Kind), string(b.Kind))
	})

	return Graph{Nodes: nodes, Links: links}
}
