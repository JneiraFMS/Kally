package pages

import (
	"net/url"
	"strconv"
	"strings"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// journalSnippetRunes borne la longueur de l'extrait affiché pour chaque
// résultat de recherche (centré sur la première correspondance).
const journalSnippetRunes = 220

// PageJournalSearch affiche la recherche plein texte du journal : formulaire
// GET (terme, type, KB liée) fonctionnant sans JavaScript, puis résultats
// (un par entrée correspondante, du jour le plus récent au plus ancien) avec
// extrait surligné.
func PageJournalSearch(currentPath string, page dto.JournalSearchPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("max-w-6xl mx-auto px-6 py-8 flex items-center justify-between gap-4 flex-wrap"),
			H1(Class("text-2xl font-semibold tracking-tight text-g-hi"), gomponents.Text("Rechercher dans le journal")),
			Div(Class("flex items-center gap-2"),
				A(Href("/journal/new"),
					Class("nord-btn-primary"),
					gomponents.Text("Nouvelle entrée"),
				),
				A(Href("/journal"),
					Class("nord-btn-secondary"),
					gomponents.Text("Retour au journal"),
				),
			),
		),
		Div(Class("max-w-6xl mx-auto px-6 pb-8 space-y-4"),
			journalSearchForm(page),
			journalSearchResults(page),
		),
	}
	return layout("Recherche — Journal", currentPath, content)
}

// journalSearchForm rend le formulaire de recherche (GET /journal/search) :
// terme libre, filtre type et filtre KB liée. Toutes les valeurs saisies
// sont réaffichées ; un lien Réinitialiser apparaît dès qu'un critère est
// actif.
func journalSearchForm(page dto.JournalSearchPage) gomponents.Node {
	criteria := page.Criteria
	fieldLabel := "block text-xs font-medium text-g-text mb-1"
	var reset gomponents.Node
	if journalSearchActive(criteria) {
		reset = A(Href("/journal/search"),
			Class("nord-btn-secondary"),
			gomponents.Text("Réinitialiser"),
		)
	}
	return Form(
		Action("/journal/search"),
		Method("get"),
		Class("bg-g-widget rounded-xl border border-g-border p-5"),
		Div(Class("flex flex-wrap items-end gap-3"),
			Div(Class("flex-1 min-w-[16rem]"),
				Label(For("journal-search-q"), Class(fieldLabel), gomponents.Text("Rechercher (texte complet) :")),
				Input(
					ID("journal-search-q"),
					Type("search"),
					Name("q"),
					Value(criteria.Query),
					AutoComplete("off"),
					Placeholder("Mot-clé, KB, type, date…"),
					Class("nord-input w-full text-sm placeholder-g-text"),
				),
			),
			Div(Class("w-40"),
				Label(For("journal-search-kind"), Class(fieldLabel), gomponents.Text("Type :")),
				Select(
					ID("journal-search-kind"),
					Name("kind"),
					Class("nord-input nord-select w-full text-sm"),
					gomponents.Group(kindFilterOptions(criteria.Kind)),
				),
			),
			Div(Class("w-48"),
				Label(For("journal-search-kb"), Class(fieldLabel), gomponents.Text("KB liée :")),
				Select(
					ID("journal-search-kb"),
					Name("kb"),
					Class("nord-input nord-select w-full text-sm"),
					gomponents.Group(kbFilterOptions(page.KnownIDs, criteria.KB)),
				),
			),
			Button(Type("submit"), Class("nord-btn-primary"), gomponents.Text("Rechercher")),
			reset,
		),
	)
}

func journalSearchActive(criteria dto.JournalSearchCriteria) bool {
	return criteria.Query != "" || criteria.Kind != "" || criteria.KB != ""
}

// kindFilterOptions rend les options du filtre type : « Tous les types »
// (valeur vide) puis Note / Résolu / À suivre.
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

// kbFilterOptions rend les options du filtre KB liée : « Toutes les KB »
// (valeur vide), les KB connues, puis la valeur sélectionnée si elle a
// disparu de la liste (filtre conservé tel quel).
func kbFilterOptions(knownIDs []string, selected string) []gomponents.Node {
	nodes := []gomponents.Node{
		Option(
			Value(""),
			gomponents.If(selected == "", gomponents.Attr("selected")),
			gomponents.Text("Toutes les KB"),
		),
	}
	seen := map[string]bool{"": true}
	for _, id := range knownIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		nodes = append(nodes, Option(
			Value(id),
			gomponents.If(id == selected, gomponents.Attr("selected")),
			gomponents.Text(id),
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

// journalSearchResults rend la liste des résultats ou l'état vide adapté
// (journal vide sans critère vs aucun résultat pour la recherche).
func journalSearchResults(page dto.JournalSearchPage) gomponents.Node {
	if len(page.Hits) == 0 {
		if !journalSearchActive(page.Criteria) {
			return Div(Class("nord-surface p-8 text-center space-y-3"),
				P(Class("text-g-text"), gomponents.Text("Le journal est vide : aucune entrée à rechercher.")),
				A(Href("/journal/new"), Class("nord-btn-primary"), gomponents.Text("Créer la première entrée")),
			)
		}
		return Div(Class("nord-surface p-8 text-center space-y-3"),
			P(Class("text-g-text"), gomponents.Text("Aucune entrée ne correspond à cette recherche.")),
			A(Href("/journal/search"), Class("nord-btn-secondary"), gomponents.Text("Effacer les critères")),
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
	return Div(Class("space-y-3"),
		P(Class("font-mono text-xs text-g-text tabular-nums"),
			gomponents.Attr("role", "status"),
			gomponents.Text(count),
		),
		Div(Class("space-y-3"), gomponents.Group(hits)),
	)
}

// journalSearchHit rend un résultat : date cliquable, heure, badge de type,
// KB liée éventuelle et extrait de contenu avec les termes surlignés.
func journalSearchHit(hit domainjournal.Hit, query string) gomponents.Node {
	date := hit.Date
	item := hit.Item
	meta := []gomponents.Node{
		A(Href("/journal/"+date),
			Class("font-mono text-xs text-g-accent-text font-semibold tabular-nums hover:underline"),
			Time(gomponents.Attr("datetime", date), gomponents.Text(date)),
		),
		Span(Class("text-xs text-g-text"), gomponents.Text(formatDateFR(date))),
	}
	if item.Time != "" {
		meta = append(meta, Time(
			gomponents.Attr("datetime", item.Time),
			Class("font-mono text-xs font-semibold text-g-hi tabular-nums"),
			gomponents.Text(item.Time),
		))
	}
	meta = append(meta, journalKindBadge(item.Kind))
	if item.KBLink != "" {
		meta = append(meta, Span(Class("inline-flex items-center gap-1 text-xs text-g-text"),
			gomponents.Text("KB liée :"),
			A(Href("/kb/detail?id="+url.QueryEscape(item.KBLink)),
				Class("font-mono text-xs text-g-accent-text font-semibold hover:underline"),
				gomponents.Text(item.KBLink),
			),
		))
	}
	return gomponents.El("article",
		Class("bg-g-widget rounded-xl border border-g-border p-4 space-y-2"),
		Div(Class("flex items-center gap-2 flex-wrap"), gomponents.Group(meta)),
		P(Class("text-sm text-g-hi break-words leading-relaxed"),
			journalSearchSnippet(item.Content, query),
		),
	)
}

// journalSearchSnippet prépare l'extrait affiché : espaces normalisés,
// fenêtre centrée sur la première correspondance si le contenu dépasse
// journalSnippetRunes, puis surlignage des termes de la requête.
func journalSearchSnippet(content, query string) gomponents.Node {
	text := strings.Join(strings.Fields(content), " ")
	runes := []rune(text)
	tokens := domainjournal.Tokens(query)
	if len(runes) > journalSnippetRunes {
		startRune := 0
		if len(tokens) > 0 {
			folded, starts := foldWithStarts(text)
			best := -1
			for _, token := range tokens {
				idx := strings.Index(folded, token)
				if idx < 0 {
					continue
				}
				if best < 0 || idx < best {
					best = idx
				}
			}
			if best >= 0 {
				startRune = runeAtOffset(starts, best, false)
			}
		}
		windowStart := startRune - journalSnippetRunes/3
		if windowStart < 0 {
			windowStart = 0
		}
		if windowStart > len(runes)-journalSnippetRunes {
			windowStart = len(runes) - journalSnippetRunes
		}
		end := windowStart + journalSnippetRunes
		snippet := string(runes[windowStart:end])
		if windowStart > 0 {
			snippet = "… " + snippet
		}
		if end < len(runes) {
			snippet += " …"
		}
		text = snippet
	}
	return highlightedJournalText(text, tokens)
}

// textRange est une plage de runes (fin exclusive) à surligner.
type textRange struct {
	start int
	end   int
}

// highlightedJournalText construit le texte avec des <mark> autour des
// occurrences des termes (recherche insensible casse/accents).
func highlightedJournalText(text string, tokens []string) gomponents.Node {
	ranges := journalHighlightRanges(text, tokens)
	if len(ranges) == 0 {
		return gomponents.Text(text)
	}
	runes := []rune(text)
	nodes := make([]gomponents.Node, 0, len(ranges)*2+1)
	pos := 0
	for _, r := range ranges {
		if r.start > pos {
			nodes = append(nodes, gomponents.Text(string(runes[pos:r.start])))
		}
		nodes = append(nodes, Mark(
			Class("journal-mark"),
			gomponents.Text(string(runes[r.start:r.end])),
		))
		pos = r.end
	}
	if pos < len(runes) {
		nodes = append(nodes, gomponents.Text(string(runes[pos:])))
	}
	return gomponents.Group(nodes)
}

// journalHighlightRanges localise les occurrences des termes repliés dans
// le texte, les convertit en plages de runes et fusionne les chevauchements.
func journalHighlightRanges(text string, tokens []string) []textRange {
	if len(tokens) == 0 {
		return nil
	}
	folded, starts := foldWithStarts(text)
	var ranges []textRange
	for _, token := range tokens {
		if token == "" {
			continue
		}
		searchFrom := 0
		for searchFrom < len(folded) {
			idx := strings.Index(folded[searchFrom:], token)
			if idx < 0 {
				break
			}
			start := searchFrom + idx
			end := start + len(token)
			ri := runeAtOffset(starts, start, false)
			rj := runeAtOffset(starts, end, true)
			if ri >= 0 && rj > ri {
				ranges = append(ranges, textRange{start: ri, end: rj})
			}
			searchFrom = end
		}
	}
	if len(ranges) == 0 {
		return nil
	}
	// Tri simple par début (les plages sont peu nombreuses).
	for i := 1; i < len(ranges); i++ {
		for j := i; j > 0 && ranges[j-1].start > ranges[j].start; j-- {
			ranges[j-1], ranges[j] = ranges[j], ranges[j-1]
		}
	}
	merged := []textRange{ranges[0]}
	for _, r := range ranges[1:] {
		last := &merged[len(merged)-1]
		if r.start <= last.end {
			if r.end > last.end {
				last.end = r.end
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

// foldWithStarts replie le texte en conservant, pour chaque rune d'origine
// (plus la fin), l'offset de sa forme repliée dans la chaîne dépliée.
func foldWithStarts(text string) (string, []int) {
	runes := []rune(text)
	starts := make([]int, len(runes)+1)
	var b strings.Builder
	b.Grow(len(text))
	for i, r := range runes {
		starts[i] = b.Len()
		b.WriteString(domainjournal.Fold(string(r)))
	}
	starts[len(runes)] = b.Len()
	return b.String(), starts
}

// runeAtOffset convertit un offset d'octets de la forme repliée en index de
// rune d'origine (début ou fin de correspondance).
func runeAtOffset(starts []int, offset int, end bool) int {
	n := len(starts) - 1
	for i := 0; i < n; i++ {
		if end {
			if starts[i] < offset && offset <= starts[i+1] {
				return i + 1
			}
			continue
		}
		if starts[i] <= offset && offset < starts[i+1] {
			return i
		}
	}
	return -1
}
