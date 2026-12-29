package pages

import (
	"net/url"
	"strconv"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageJournalSearch affiche la recherche plein texte du journal : formulaire
// GET (terme, type, KB liée) fonctionnant sans JavaScript, puis résultats
// avec extrait surligné.
func PageJournalSearch(currentPath string, page dto.JournalSearchPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Rechercher dans le journal")),
				P(Class("page-sub"), gomponents.Text("Recherche plein texte sur le contenu et les métadonnées des entrées.")),
			),
			Div(Class("page-head-actions"),
				A(Href("/journal/new"), Class("btn btn-primary btn-sm"), gomponents.Text("Nouvelle entrée")),
				A(Href("/journal"), Class("btn btn-secondary btn-sm"), gomponents.Text("Retour au journal")),
			),
		),
		Div(Class("search-page"),
			journalSearchForm(page),
			journalSearchResults(page),
		),
	}
	return layout("Recherche — Journal", currentPath, content)
}

func journalSearchForm(page dto.JournalSearchPage) gomponents.Node {
	criteria := page.Criteria
	var reset gomponents.Node
	if journalSearchActive(criteria) {
		reset = A(Href("/journal/search"), Class("btn btn-secondary"), gomponents.Text("Réinitialiser"))
	}
	return Form(Action("/journal/search"), Method("get"), Class("filter-form"),
		Div(Class("field field-grow"),
			Label(For("journal-search-q"), Class("field-label"), gomponents.Text("Rechercher (texte complet)")),
			Input(ID("journal-search-q"), Type("search"), Name("q"), Value(criteria.Query), AutoComplete("off"),
				Placeholder("Mot-clé, KB, type, date…"), Class("input")),
		),
		Div(Class("field"),
			Label(For("journal-search-kind"), Class("field-label"), gomponents.Text("Type")),
			Select(ID("journal-search-kind"), Name("kind"), Class("select"),
				gomponents.Group(kindFilterOptions(criteria.Kind))),
		),
		Div(Class("field"),
			Label(For("journal-search-kb"), Class("field-label"), gomponents.Text("KB liée")),
			Select(ID("journal-search-kb"), Name("kb"), Class("select"),
				gomponents.Group(kbFilterOptions(page.KnownIDs, criteria.KB))),
		),
		Button(Type("submit"), Class("btn btn-primary"), gomponents.Text("Rechercher")),
		reset,
	)
}

func journalSearchActive(criteria dto.JournalSearchCriteria) bool {
	return criteria.Query != "" || criteria.Kind != "" || criteria.KB != ""
}

func kindFilterOptions(selected domainjournal.Kind) []gomponents.Node {
	options := []struct {
		value domainjournal.Kind
		label string
	}{
		{"", "Tous les types"},
		{domainjournal.KindNote, "Note"},
		{domainjournal.KindResolved, "Résolu"},
		{domainjournal.KindTodo, "À suivre"},
	}
	nodes := make([]gomponents.Node, 0, len(options))
	for _, option := range options {
		nodes = append(nodes, Option(
			Value(string(option.value)),
			gomponents.If(option.value == selected, gomponents.Attr("selected")),
			gomponents.Text(option.label),
		))
	}
	return nodes
}

func kbFilterOptions(knownIDs []string, selected string) []gomponents.Node {
	nodes := []gomponents.Node{
		Option(Value(""), gomponents.If(selected == "", gomponents.Attr("selected")), gomponents.Text("Toutes les KB")),
	}
	seen := map[string]bool{"": true}
	for _, id := range knownIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		nodes = append(nodes, Option(Value(id), gomponents.If(id == selected, gomponents.Attr("selected")), gomponents.Text(id)))
	}
	if selected != "" && !seen[selected] {
		nodes = append(nodes, Option(Value(selected), gomponents.Attr("selected"), gomponents.Text(selected)))
	}
	return nodes
}

func journalSearchResults(page dto.JournalSearchPage) gomponents.Node {
	if len(page.Hits) == 0 {
		if !journalSearchActive(page.Criteria) {
			return Div(Class("empty-state"),
				P(Class("empty-title"), gomponents.Text("Le journal est vide : aucune entrée à rechercher.")),
				A(Href("/journal/new"), Class("btn btn-primary"), gomponents.Text("Créer la première entrée")),
			)
		}
		return Div(Class("empty-state"),
			P(Class("empty-title"), gomponents.Text("Aucune entrée ne correspond à cette recherche.")),
			A(Href("/journal/search"), Class("btn btn-secondary"), gomponents.Text("Effacer les critères")),
		)
	}

	count := strconv.Itoa(len(page.Hits)) + " résultat"
	if len(page.Hits) > 1 {
		count += "s"
	}
	hits := make([]gomponents.Node, 0, len(page.Hits))
	for _, hit := range page.Hits {
		hits = append(hits, journalSearchHit(hit, page.Criteria.Query))
	}
	return Div(Class("search-results"),
		P(Class("results-count tabular"), Role("status"), gomponents.Text(count)),
		Div(Class("result-list"), gomponents.Group(hits)),
	)
}

func journalSearchHit(hit domainjournal.Hit, query string) gomponents.Node {
	date := hit.Date
	item := hit.Item
	meta := []gomponents.Node{
		A(Href("/journal/"+date), Class("result-id mono tabular"),
			Time(gomponents.Attr("datetime", date), gomponents.Text(date))),
		Span(Class("result-date"), gomponents.Text(formatDateFR(date))),
	}
	if item.Time != "" {
		meta = append(meta, Time(gomponents.Attr("datetime", item.Time), Class("result-time mono tabular"), gomponents.Text(item.Time)))
	}
	meta = append(meta, journalKindBadge(item.Kind))
	if item.KBLink != "" {
		meta = append(meta,
			A(Href("/kb/detail?id="+url.QueryEscape(item.KBLink)), Class("tag-link mono"), gomponents.Text(item.KBLink)))
	}
	return Article(Class("result-card"),
		Div(Class("result-meta"), gomponents.Group(meta)),
		P(Class("result-excerpt"), highlightSnippet(item.Content, query, 0)),
	)
}
