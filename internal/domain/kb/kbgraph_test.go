package kb

import (
	"slices"
	"testing"
)

func graphNodeByID(g Graph, id string) (GraphNode, bool) {
	for _, n := range g.Nodes {
		if n.ID == id {
			return n, true
		}
	}
	return GraphNode{}, false
}

func graphLinksOfKind(g Graph, kind GraphEdgeKind) []GraphLink {
	links := []GraphLink{}
	for _, l := range g.Links {
		if l.Kind == kind {
			links = append(links, l)
		}
	}
	return links
}

// TestBuildGraph : le graphe expose des nœuds KB (point), Tag (losange) et
// T-code (carré) ; les tags partagés passent par un nœud Tag (plus d'arête
// KB–KB de tag), les T-codes par un nœud T-code, les liens [[...]] restent
// des arêtes directes KB–KB de type lien.
func TestBuildGraph(t *testing.T) {
	a, err := NewKB("KB-0002", "erreur A", "faire /nME22N", "", "cc_flow", "mm")
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}
	b, err := NewKB("KB-0001", "erreur B", "voir [[KB-0002]] et [[KB-ABSENTE]]", "utiliser MM02", "cc_flow")
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}
	// T-code uniquement dans l'Erreur : jamais lié au graphe.
	c, err := NewKB("KB-0003", "erreur avec FB60", "rien", "", "autre")
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}

	g := BuildGraph([]KB{a, b, c})

	// Nœuds KB, tous présents une seule fois.
	kbNodes := []GraphNode{}
	for _, n := range g.Nodes {
		if n.Kind == GraphNodeKB {
			kbNodes = append(kbNodes, n)
		}
	}
	if len(kbNodes) != 3 {
		t.Fatalf("nœuds KB = %d, want 3: %+v", len(kbNodes), g.Nodes)
	}
	for _, id := range []string{"KB-0001", "KB-0002", "KB-0003"} {
		if n, ok := graphNodeByID(g, id); !ok || n.Kind != GraphNodeKB || n.Label != id {
			t.Errorf("nœud KB %q = %+v (ok=%v)", id, n, ok)
		}
	}

	// Nœud Tag partagé, dédupliqué, avec son kind/type.
	tag, ok := graphNodeByID(g, "tag:cc_flow")
	if !ok || tag.Kind != GraphNodeTag || tag.Label != "cc_flow" {
		t.Errorf("nœud tag = %+v (ok=%v)", tag, ok)
	}
	for _, tagName := range []string{"tag:mm", "tag:autre"} {
		if _, ok := graphNodeByID(g, tagName); !ok {
			t.Errorf("nœud tag %q manquant", tagName)
		}
	}

	// Nœuds T-code (Notes + Résolution uniquement).
	for _, code := range []string{"tcode:ME22N", "tcode:MM02"} {
		n, ok := graphNodeByID(g, code)
		if !ok || n.Kind != GraphNodeTCode || n.Label != code[6:] {
			t.Errorf("nœud T-code %q = %+v (ok=%v)", code, n, ok)
		}
	}
	if _, ok := graphNodeByID(g, "tcode:FB60"); ok {
		t.Errorf("T-code présent seulement dans l'Erreur ne doit pas créer de nœud")
	}

	// Arêtes de tag : KB → Tag (deux KB partagent cc_flow = deux arêtes,
	// aucune arête directe KB–KB de tag).
	tagLinks := graphLinksOfKind(g, GraphEdgeTag)
	wantTag := []GraphLink{
		{From: "KB-0001", To: "tag:cc_flow", Kind: GraphEdgeTag},
		{From: "KB-0002", To: "tag:cc_flow", Kind: GraphEdgeTag},
		{From: "KB-0002", To: "tag:mm", Kind: GraphEdgeTag},
		{From: "KB-0003", To: "tag:autre", Kind: GraphEdgeTag},
	}
	if !slices.Equal(tagLinks, wantTag) {
		t.Errorf("arêtes tag = %+v, want %+v", tagLinks, wantTag)
	}
	for _, l := range tagLinks {
		if l.From == "KB-0001" && l.To == "KB-0002" || l.From == "KB-0002" && l.To == "KB-0001" {
			t.Errorf("arête KB–KB de tag encore présente: %+v", l)
		}
	}

	// Arêtes T-code : KB → T-code.
	tcodeLinks := graphLinksOfKind(g, GraphEdgeTCode)
	wantTCode := []GraphLink{
		{From: "KB-0001", To: "tcode:MM02", Kind: GraphEdgeTCode},
		{From: "KB-0002", To: "tcode:ME22N", Kind: GraphEdgeTCode},
	}
	if !slices.Equal(tcodeLinks, wantTCode) {
		t.Errorf("arêtes T-code = %+v, want %+v", tcodeLinks, wantTCode)
	}

	// Liens explicites : une arête KB–KB dédupliquée, cible absente ignorée.
	linkLinks := graphLinksOfKind(g, GraphEdgeLink)
	wantLink := []GraphLink{{From: "KB-0001", To: "KB-0002", Kind: GraphEdgeLink}}
	if !slices.Equal(linkLinks, wantLink) {
		t.Errorf("arêtes lien = %+v, want %+v", linkLinks, wantLink)
	}

	// Déterminisme : deux constructions donnent exactement le même graphe.
	if again := BuildGraph([]KB{b, c, a}); !slices.Equal(again.Nodes, g.Nodes) || !slices.Equal(again.Links, g.Links) {
		t.Errorf("BuildGraph() non déterministe selon l'ordre d'entrée")
	}
}

// TestBuildGraphDropsTagDuplicate : un T-code déjà porté comme tag par la
// même KB ne crée ni nœud T-code ni arête T-code ; le tag reste le lien.
func TestBuildGraphDropsTagDuplicate(t *testing.T) {
	dup, err := NewKB("KB0105716", "erreur", "notes", "créer la vue dans MM01 puis ME22N", "cc_flow", "mm01")
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}
	g := BuildGraph([]KB{dup})

	if _, ok := graphNodeByID(g, "tcode:MM01"); ok {
		t.Errorf("nœud T-code MM01 présent alors que le tag mm01 existe sur la même KB")
	}
	if n, ok := graphNodeByID(g, "tag:mm01"); !ok || n.Kind != GraphNodeTag {
		t.Errorf("nœud tag mm01 = %+v (ok=%v), want nœud Tag conservé", n, ok)
	}
	if n, ok := graphNodeByID(g, "tcode:ME22N"); !ok || n.Kind != GraphNodeTCode {
		t.Errorf("nœud T-code ME22N = %+v (ok=%v)", n, ok)
	}
	for _, l := range g.Links {
		if l.From == "KB0105716" && l.To == "tcode:MM01" {
			t.Errorf("arête T-code en double encore présente: %+v", l)
		}
	}
}

// TestBuildGraphVide : aucune KB → graphe vide (listes non nil pour éviter
// les surprises de template).
func TestBuildGraphVide(t *testing.T) {
	g := BuildGraph(nil)
	if len(g.Nodes) != 0 || len(g.Links) != 0 {
		t.Errorf("BuildGraph(nil) = %+v, want vide", g)
	}
}
