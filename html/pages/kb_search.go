package pages

import (
	"net/url"
	"strconv"
	"strings"

	"grz/internal/application/dto"
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageKBSearch affiche la recherche plein texte des KB : formulaire GET
// (terme, tag) fonctionnant sans JavaScript, puis résultats avec extrait
// de la section pertinente et termes surlignés.
func PageKBSearch(currentPath string, page dto.KBSearchPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Rechercher dans les KB")),
				P(Class("page-sub"), gomponents.Text("Recherche plein texte sur l'ID, les tags, l'erreur, les notes et la résolution.")),
			),
			Div(Class("page-head-actions"),
				A(Href("/kb/new"), Class("btn btn-primary btn-sm"), gomponents.Text("Nouvelle fiche")),
				A(Href("/"), Class("btn btn-secondary btn-sm"), gomponents.Text("Retour aux fiches")),
			),
		),
		Div(Class("search-page"),
			kbSearchForm(page),
			kbSearchResults(page),
		),
	}
	return layout("Recherche — KB", currentPath, content)
}

func kbSearchForm(page dto.KBSearchPage) gomponents.Node {
	criteria := page.Criteria
	var reset gomponents.Node
	if kbSearchActive(criteria) {
		reset = A(Href("/kb/search"), Class("btn btn-secondary"), gomponents.Text("Réinitialiser"))
	}
	return Form(Action("/kb/search"), Method("get"), Class("filter-form"),
		Div(Class("field field-grow"),
			Label(For("kb-search-q"), Class("field-label"), gomponents.Text("Rechercher (texte complet)")),
			Input(ID("kb-search-q"), Type("search"), Name("q"), Value(criteria.Query), AutoComplete("off"),
				Placeholder("Symptôme, T-code, ID, tag, extrait de solution…"), Class("input")),
		),
		Div(Class("field"),
			Label(For("kb-search-tag"), Class("field-label"), gomponents.Text("Tag")),
			Select(ID("kb-search-tag"), Name("tag"), Class("select"),
				gomponents.Group(kbSearchTagOptions(page.KnownTags, criteria.Tag))),
		),
		Button(Type("submit"), Class("btn btn-primary"), gomponents.Text("Rechercher")),
		reset,
	)
}

func kbSearchActive(criteria dto.KBSearchCriteria) bool {
	return criteria.Query != "" || criteria.Tag != ""
}

func kbSearchTagOptions(known []string, selected string) []gomponents.Node {
	nodes := []gomponents.Node{
		Option(Value(""), gomponents.If(selected == "", gomponents.Attr("selected")), gomponents.Text("Tous les tags")),
	}
	seen := map[string]bool{"": true}
	for _, tag := range known {
		if seen[tag] {
			continue
		}
		seen[tag] = true
		nodes = append(nodes, Option(Value(tag), gomponents.If(tag == selected, gomponents.Attr("selected")), gomponents.Text(tag)))
	}
	if selected != "" && !seen[selected] {
		nodes = append(nodes, Option(Value(selected), gomponents.Attr("selected"), gomponents.Text(selected)))
	}
	return nodes
}

func kbSearchResults(page dto.KBSearchPage) gomponents.Node {
	if len(page.Hits) == 0 {
		if !kbSearchActive(page.Criteria) {
			return Div(Class("empty-state"),
				P(Class("empty-title"), gomponents.Text("Aucune KB enregistrée : aucune fiche à rechercher.")),
				A(Href("/kb/new"), Class("btn btn-primary"), gomponents.Text("Créer une première fiche")),
			)
		}
		return Div(Class("empty-state"),
			P(Class("empty-title"), gomponents.Text("Aucune KB ne correspond à cette recherche.")),
			A(Href("/kb/search"), Class("btn btn-secondary"), gomponents.Text("Effacer les critères")),
		)
	}

	count := strconv.Itoa(len(page.Hits)) + " résultat"
	if len(page.Hits) > 1 {
		count += "s"
	}
	hits := make([]gomponents.Node, 0, len(page.Hits))
	for _, hit := range page.Hits {
		hits = append(hits, kbSearchHit(hit, page.Criteria.Query))
	}
	return Div(Class("search-results"),
		P(Class("results-count tabular"), Role("status"), gomponents.Text(count)),
		Div(Class("result-list"), gomponents.Group(hits)),
	)
}

func kbSearchHit(hit kb.Hit, query string) gomponents.Node {
	k := hit.KB
	meta := []gomponents.Node{
		A(Href("/kb/detail?id="+url.QueryEscape(k.ID)), Class("result-id mono"), gomponents.Text(k.ID)),
	}
	if module := moduleKB(k); module != "" {
		meta = append(meta, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("result-module"), gomponents.Text(module)))
	}
	if !k.Modified.IsZero() {
		meta = append(meta, Span(Class("result-date tabular"), gomponents.Text(k.Modified.Format("2006-01-02"))))
	}

	titre, fallback := cardTitle(k)
	titleClass := "result-title"
	if fallback {
		titleClass += " is-fallback"
	}

	body := []gomponents.Node{
		Div(Class("result-meta"), gomponents.Group(meta)),
		P(Class(titleClass), gomponents.Text(titre)),
	}
	if len(k.Tags) > 0 {
		body = append(body, Div(Class("result-tags"), gomponents.Group(tagLinks(k.Tags))))
	}
	if query != "" && hit.Field != "" {
		body = append(body, Div(Class("result-snippet"),
			Span(Class("result-field-label"), gomponents.Text(kbSearchFieldLabel(hit.Field))),
			P(Class("result-excerpt"), highlightSnippet(kbSearchFieldValue(k, hit.Field), query, 0)),
		))
	} else if rest := cardExcerpt(k); rest != "" {
		body = append(body, P(Class("result-excerpt"), gomponents.Text(rest)))
	}
	return Article(Class("result-card"), gomponents.Group(body))
}

// tagLinks rend les tags d'une KB comme liens vers le filtre de l'accueil.
func tagLinks(tags []string) []gomponents.Node {
	nodes := make([]gomponents.Node, 0, len(tags))
	for i, tag := range tags {
		if i > 0 {
			nodes = append(nodes, Span(Class("meta-sep"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("·")))
		}
		nodes = append(nodes, A(Href("/?tag="+url.QueryEscape(tag)), Class("tag-link mono"), gomponents.Text(tag)))
	}
	return nodes
}

func kbSearchFieldLabel(field kb.SearchField) string {
	switch field {
	case kb.SearchFieldErreur:
		return "Erreur"
	case kb.SearchFieldNotes:
		return "Notes"
	case kb.SearchFieldResolution:
		return "Résolution"
	case kb.SearchFieldTags:
		return "Tags"
	default:
		return "ID"
	}
}

func kbSearchFieldValue(k kb.KB, field kb.SearchField) string {
	switch field {
	case kb.SearchFieldErreur:
		return k.Erreur
	case kb.SearchFieldNotes:
		return k.Notes
	case kb.SearchFieldResolution:
		return k.Resolution
	case kb.SearchFieldTags:
		return strings.Join(k.Tags, " ")
	default:
		return k.ID
	}
}
