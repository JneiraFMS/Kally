package pages

import (
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// tableColumns : colonnes de la vue tableau haute densité — libellé
// affiché et clé de tri (data-sort-column, script sortScript).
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

// tableHeaders : libellés des colonnes (compatibilité test / lecture).
var tableHeaders = func() []string {
	labels := make([]string, 0, len(tableColumns))
	for _, c := range tableColumns {
		labels = append(labels, c.Label)
	}
	return labels
}()

// kbTable : la vue tableau haute densité — en-têtes triables (fond bloc
// quasi-neutre), lignes compactes h-11 (44px) cliquables (toute la ligne
// ouvre le tiroir), ID mono cliquable, module dérivé, titre + 1re ligne
// d'erreur tronqués, tag principal, premier T-code, date tabular-nums à
// droite. Le conteneur porte data-fuzzy-view="table" : le moteur fuzzy ne
// compte chaque vue qu'une fois (voir fuzzyScript), et la bascule
// (viewScript) la cache par défaut.
func kbTable(kbs []kb.KB) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(kbs))
	for _, k := range kbs {
		rows = append(rows, kbTableRow(k))
	}

	var headCells []gomponents.Node
	for _, col := range tableColumns {
		headCells = append(headCells, Th(
			Scope("col"),
			// Entête discret : petites capitales espacées, fond bloc porté
			// par la ligne (kbTable). Le bouton trie la colonne.
			Class("px-4 py-2.5 text-left text-xs text-g-text font-medium uppercase tracking-wider"),
			Button(
				Type("button"),
				Class("inline-flex items-center gap-1 uppercase tracking-wider text-g-text hover:text-g-hi transition-colors"),
				gomponents.Attr("data-sort-column", col.Key),
				gomponents.Attr("aria-label", "Trier par "+col.Label),
				Span(gomponents.Text(col.Label)),
			),
		))
	}

	return Div(
		ID("kb-table"),
		// Cachée par la bascule (home_search.go) ; alignée sur le conteneur
		// principal max-w-6xl.
		Class("hidden max-w-6xl mx-auto px-6 pb-8"),
		gomponents.Attr("data-fuzzy-view", "table"),
		// Surface carte : cadre arrondi bordé, en-têtes sur fond bloc,
		// défilement horizontal sur petits écrans (overflow-x-auto).
		Div(Class("overflow-x-auto rounded-xl border border-g-border bg-g-widget"),
			// L'ancre d'injection des lignes locales (grz-local) vit sur
			// le corps du tableau.
			Table(Class("w-full min-w-[680px] text-sm border-collapse text-left"),
				THead(
					Tr(
						Class("bg-g-block border-b border-g-border"),
						gomponents.Group(headCells),
					),
				),
				gomponents.El("tbody",
					ID("kb-table-rows"),
					gomponents.Group(rows),
				),
			),
		),
	)
}

// kbTableRow : une ligne compacte (44px) cliquable sur toute sa largeur —
// le tiroir s'ouvre via data-kb-drawer (data-kb-href fournit le repli natif),
// tout en conservant le lien ID cliquable.
func kbTableRow(k kb.KB) gomponents.Node {
	nodes := []gomponents.Node{
		Class("h-11 hover:bg-g-block transition-colors border-b border-g-border cursor-pointer"),
		Data("search", searchText(k)),
		gomponents.Attr("data-kb-drawer", k.ID),
		gomponents.Attr("data-kb-href", "/kb/detail?id="+k.ID),
	}
	nodes = append(nodes, sortAttrs(k)...)
	nodes = append(nodes,
		Td(Class("px-4 font-mono text-xs"),
			A(Href("/kb/detail?id="+k.ID),
				Class("text-g-accent-text hover:underline"),
				gomponents.Text(k.ID))),
		Td(Class("px-4 text-xs text-g-text"), gomponents.Text(moduleSAPLabel(k))),
		Td(Class("px-4 text-g-text"),
			Div(Class("max-w-2xl truncate"), gomponents.Text(excerpt(k.Erreur, 90)))),
		Td(Class("px-4 font-mono text-[11px] text-g-text"), gomponents.Text(firstTagOrNull(k))),
		Td(Class("px-4 font-mono text-[11px] text-g-text"), gomponents.Text(firstTCodeOrNull(k))),
		Td(Class("px-4 text-xs text-g-text text-right"),
			gomponents.If(!k.Modified.IsZero(),
				Span(Class("tabular-nums"), gomponents.Text(k.Modified.Format("2006-01-02"))))),
	)
	return Tr(nodes...)
}

// moduleSAPLabel : libellé module, tiret absent si non dérivable.
func moduleSAPLabel(k kb.KB) string {
	if m := moduleSAP(k.Tags); m != "" {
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

// firstTCodeOrNull : premier T-code dérivé, « — » si aucun.
func firstTCodeOrNull(k kb.KB) string {
	if codes := kBTcodes(k); len(codes) > 0 {
		return codes[0]
	}
	return "—"
}
