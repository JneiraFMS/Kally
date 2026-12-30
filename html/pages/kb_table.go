package pages

import (
	"net/url"

	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// tableColumns : colonnes de la vue tableau — libellé affiché et clé de
// tri (data-sort-column, kb.js).
var tableColumns = []struct {
	Label string
	Key   string
}{
	{"Identifiant", "id"},
	{"Module", "module"},
	{"Titre", "title"},
	{"Tag", "tag"},
	{"T-codes", "tcodes"},
	{"Date", "modified"},
}

// kbTable rend le tableau dense : en-têtes triables, lignes de 44 px
// cliquables, défilement horizontal interne sur petit écran.
func kbTable(rows []gomponents.Node) gomponents.Node {
	headCells := make([]gomponents.Node, 0, len(tableColumns))
	for _, col := range tableColumns {
		cls := "th-sort"
		if col.Key == "modified" {
			cls += " th-right"
		}
		headCells = append(headCells, Th(
			Scope("col"),
			Class(cls),
			Button(
				Type("button"),
				Class("th-sort-btn"),
				Data("sort-column", col.Key),
				gomponents.Attr("aria-label", "Trier par "+col.Label),
				Span(gomponents.Text(col.Label)),
				Span(Class("sort-arrow"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("↕")),
			),
		))
	}

	return Div(Class("table-wrap kb-table-wrap"),
		Table(Class("kb-table"),
			THead(Tr(gomponents.Group(headCells))),
			gomponents.El("tbody", ID("kb-table-rows"), gomponents.Group(rows)),
		),
	)
}

// kbTableRow rend une ligne du tableau dense : ID mono cliquable, module,
// titre tronqué, tag principal, premier T-code, date tabular-nums alignée à
// droite. Toute la ligne ouvre le lecteur/tiroir via data-kb-open.
func kbTableRow(k kb.KB) gomponents.Node {
	titre, _ := cardTitle(k)
	attrs := append([]gomponents.Node{
		Class("kb-row"),
		Data("kb-row", "1"),
		Data("kb-href", "/kb/detail?id="+url.QueryEscape(k.ID)),
	}, kbItemAttrs(k)...)
	attrs = append(attrs,
		Td(Class("td-id"),
			A(Href("/kb/detail?id="+url.QueryEscape(k.ID)), Class("mono id-link"), gomponents.Text(k.ID))),
		Td(Class("td-module"), gomponents.Text(moduleSAPLabel(k))),
		Td(Class("td-title"), Div(Class("truncate"), gomponents.Text(excerpt(titre, 90)))),
		Td(Class("td-tag mono"), gomponents.Text(firstTagOrNull(k))),
		Td(Class("td-tcode mono"), gomponents.Text(firstTCodeOrNull(k))),
		Td(Class("td-date tabular"),
			gomponents.If(!k.Modified.IsZero(), Span(gomponents.Text(k.Modified.Format("2006-01-02"))))),
	)
	return Tr(attrs...)
}

// moduleSAPLabel : libellé module, tiret si non dérivable.
func moduleSAPLabel(k kb.KB) string {
	if m := moduleKB(k); m != "" {
		return m
	}
	return "—"
}

// firstTagOrNull : premier tag, « — » sans tag.
func firstTagOrNull(k kb.KB) string {
	if len(k.Tags) > 0 {
		return k.Tags[0]
	}
	return "—"
}

// firstTCodeOrNull : premier T-code, « — » si aucun.
func firstTCodeOrNull(k kb.KB) string {
	if codes := displayTCodes(k); len(codes) > 0 {
		return codes[0]
	}
	return "—"
}
