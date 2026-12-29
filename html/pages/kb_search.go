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
// (terme, tag) fonctionnant sans JavaScript, puis résultats (un par KB
// correspondante, dans l'ordre du dépôt) avec extrait de la section
// pertinente et termes surlignés.
func PageKBSearch(currentPath string, page dto.KBSearchPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("max-w-[1600px] mx-auto px-6 py-8 flex items-center justify-between gap-4 flex-wrap"),
			H1(Class("text-2xl font-semibold tracking-tight text-g-hi"), gomponents.Text("Rechercher dans les KB")),
			Div(Class("flex items-center gap-2"),
				A(Href("/kb/new"),
					Class("nord-btn-primary"),
					gomponents.Text("Créer une KB"),
				),
				A(Href("/"),
					Class("nord-btn-secondary"),
					gomponents.Text("Retour à l'accueil"),
				),
			),
		),
		Div(Class("max-w-[1600px] mx-auto px-6 pb-8 space-y-4"),
			kbSearchForm(page),
			kbSearchResults(page),
		),
	}
	return layout("Recherche — KB", currentPath, content)
}

// kbSearchForm rend le formulaire de recherche (GET /kb/search) : terme
// libre et filtre tag. Toutes les valeurs saisies sont réaffichées ; un lien
// Réinitialiser apparaît dès qu'un critère est actif.
func kbSearchForm(page dto.KBSearchPage) gomponents.Node {
	criteria := page.Criteria
	fieldLabel := "block text-xs font-medium text-g-text mb-1"
	var reset gomponents.Node
	if kbSearchActive(criteria) {
		reset = A(Href("/kb/search"),
			Class("nord-btn-secondary"),
			gomponents.Text("Réinitialiser"),
		)
	}
	return Form(
		Action("/kb/search"),
		Method("get"),
		Class("bg-g-widget rounded-xl border border-g-border p-5"),
		Div(Class("flex flex-wrap items-end gap-3"),
			Div(Class("flex-1 min-w-[16rem]"),
				Label(For("kb-search-q"), Class(fieldLabel), gomponents.Text("Rechercher (texte complet) :")),
				Input(
					ID("kb-search-q"),
					Type("search"),
					Name("q"),
					Value(criteria.Query),
					AutoComplete("off"),
					Placeholder("Symptôme, T-code, ID, tag, extrait de solution…"),
					Class("nord-input w-full text-sm placeholder-g-text"),
				),
			),
			Div(Class("w-48"),
				Label(For("kb-search-tag"), Class(fieldLabel), gomponents.Text("Tag :")),
				Select(
					ID("kb-search-tag"),
					Name("tag"),
					Class("nord-input nord-select w-full text-sm"),
					gomponents.Group(kbSearchTagOptions(page.KnownTags, criteria.Tag)),
				),
			),
			Button(Type("submit"), Class("nord-btn-primary"), gomponents.Text("Rechercher")),
			reset,
		),
	)
}

func kbSearchActive(criteria dto.KBSearchCriteria) bool {
	return criteria.Query != "" || criteria.Tag != ""
}

// kbSearchTagOptions rend le filtre tag : « Tous les tags » (valeur vide),
// les tags connus triés, puis la valeur sélectionnée si elle a disparu de la
// liste (filtre conservé tel quel).
func kbSearchTagOptions(known []string, selected string) []gomponents.Node {
	nodes := []gomponents.Node{
		Option(
			Value(""),
			gomponents.If(selected == "", gomponents.Attr("selected")),
			gomponents.Text("Tous les tags"),
		),
	}
	seen := map[string]bool{"": true}
	for _, tag := range known {
		if seen[tag] {
			continue
		}
		seen[tag] = true
		nodes = append(nodes, Option(
			Value(tag),
			gomponents.If(tag == selected, gomponents.Attr("selected")),
			gomponents.Text(tag),
		))
	}
	if selected != "" && !seen[selected] {
		nodes = append(nodes, Option(
			Value(selected),
			gomponents.Attr("selected"),
			gomponents.Text(selected),
		))
	}
	return nodes
}

// kbSearchResults rend la liste des résultats ou l'état vide adapté (aucune
// KB dans la base vs recherche active sans résultat).
func kbSearchResults(page dto.KBSearchPage) gomponents.Node {
	if len(page.Hits) == 0 {
		if !kbSearchActive(page.Criteria) {
			return Div(Class("nord-surface p-8 text-center space-y-3"),
				P(Class("text-g-text"), gomponents.Text("Aucune KB enregistrée : aucune fiche à rechercher.")),
				A(Href("/kb/new"), Class("nord-btn-primary"), gomponents.Text("Créer une première KB")),
			)
		}
		return Div(Class("nord-surface p-8 text-center space-y-3"),
			P(Class("text-g-text"), gomponents.Text("Aucune KB ne correspond à cette recherche.")),
			A(Href("/kb/search"), Class("nord-btn-secondary"), gomponents.Text("Effacer les critères")),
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
	return Div(Class("space-y-3"),
		P(Class("font-mono text-xs text-g-text tabular-nums"),
			gomponents.Attr("role", "status"),
			gomponents.Text(count),
		),
		Div(Class("space-y-3"), gomponents.Group(hits)),
	)
}

// kbSearchHit rend un résultat : ID cliquable vers la fiche, module et date
// dérivés, titre, tags, puis extrait de la section correspondante avec les
// termes surlignés (ou extrait standard quand la requête est vide).
func kbSearchHit(hit kb.Hit, query string) gomponents.Node {
	k := hit.KB
	meta := []gomponents.Node{
		A(Href("/kb/detail?id="+url.QueryEscape(k.ID)),
			Class("font-mono text-xs text-g-accent-text font-semibold tabular-nums hover:underline"),
			gomponents.Text(k.ID),
		),
	}
	if module := moduleSAP(k.Tags); module != "" {
		meta = append(meta,
			Span(Class("text-xs text-g-text"), gomponents.Text("·")),
			Span(Class("text-xs text-g-text"), gomponents.Text(module)),
		)
	}
	if !k.Modified.IsZero() {
		meta = append(meta,
			Span(Class("ml-auto shrink-0 font-mono text-[11px] text-g-text tabular-nums"),
				gomponents.Text(k.Modified.Format("2006-01-02"))),
		)
	}

	titre, fallback := cardTitle(k)
	titleClass := "text-sm font-semibold text-g-hi"
	if fallback {
		titleClass = "text-sm italic font-medium text-g-text"
	}

	body := []gomponents.Node{
		Div(Class("flex items-center gap-2 flex-wrap"), gomponents.Group(meta)),
		P(Class(titleClass), gomponents.Text(titre)),
	}
	if len(k.Tags) > 0 {
		body = append(body, Div(Class("flex flex-wrap items-center gap-1.5"),
			gomponents.Group(tagLinks(k.Tags))))
	}
	if query != "" && hit.Field != "" {
		body = append(body, Div(Class("space-y-1"),
			Span(Class("text-[11px] uppercase tracking-wider text-g-text"),
				gomponents.Text(kbSearchFieldLabel(hit.Field))),
			P(Class("text-sm text-g-hi break-words leading-relaxed"),
				highlightSnippet(kbSearchFieldValue(k, hit.Field), query, 0)),
		))
	} else if rest := cardExcerpt(k); rest != "" {
		body = append(body, P(Class("text-sm text-g-text break-words leading-relaxed"),
			gomponents.Text(rest)))
	}
	return gomponents.El("article",
		Class("bg-g-widget rounded-xl border border-g-border p-4 space-y-2"),
		gomponents.Group(body),
	)
}

// tagLinks rend les tags d'une KB comme liens vers le filtre de l'accueil
// (même affordance que les cartes, sans pilule).
func tagLinks(tags []string) []gomponents.Node {
	nodes := make([]gomponents.Node, 0, len(tags))
	for _, tag := range tags {
		nodes = append(nodes, A(Href("/?tag="+url.QueryEscape(tag)),
			Class("font-mono text-[11px] text-g-text hover:text-g-hi transition-colors"),
			gomponents.Text(tag),
		))
	}
	return nodes
}

// kbSearchFieldLabel nomme la section dont l'extrait est affiché.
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

// kbSearchFieldValue retourne le texte source de l'extrait affiché.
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
