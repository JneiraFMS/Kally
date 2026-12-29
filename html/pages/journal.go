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

// PageJournal affiche le journal quotidien : carte Aujourd'hui, composeur
// enrichi (type segmenté, Markdown, sélecteur multi-KB avec recherche),
// filtres d'historique (texte + type) et timeline groupée par date.
func PageJournal(currentPath string, page dto.JournalPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Journal")),
				P(Class("page-sub"), gomponents.Text("Notez au fil de la journée : constats, résolutions et points à suivre.")),
			),
			Div(Class("page-head-actions"),
				A(Href("/journal/search"), Class("btn btn-ghost btn-sm"), gomponents.Text("Recherche avancée")),
				A(Href("/journal/new"), Class("btn btn-secondary btn-sm"), gomponents.Text("Nouvelle entrée")),
			),
		),
		Div(Class("journal-layout"),
			Div(Class("journal-top"),
				todayCard(page.Today, page.TodayExists),
				journalComposer(page),
			),
		),
	}
	content = append(content, entriesSection(page.Entries, page.KnownIDs)...)
	return layout("Journal", currentPath, content)
}

// todayCard : la note du jour — ouvrable ou créable en un clic.
func todayCard(today string, todayExists bool) gomponents.Node {
	var action gomponents.Node
	if todayExists {
		action = A(Href("/journal/"+today), Class("btn btn-secondary btn-sm"), gomponents.Text("Ouvrir la note du jour"))
	} else {
		action = A(Href("/journal/new"), Class("btn btn-secondary btn-sm"), gomponents.Text("Créer la note du jour"))
	}
	var titre gomponents.Node
	if today != "" {
		titre = Time(gomponents.Attr("datetime", today), Class("tabular"), gomponents.Text(formatDateFR(today)))
	} else {
		titre = gomponents.Text("Note du jour")
	}
	return Div(Class("today-card"),
		Div(Class("today-text"),
			P(Class("today-label"), gomponents.Text("Aujourd'hui")),
			H2(Class("today-date"), titre),
		),
		action,
	)
}

// journalComposer rend le composeur inline du jour : type segmenté (Note /
// Résolu / À suivre), contenu Markdown (collage d'images) et sélecteur
// multi-KB déployable avec recherche et cases à cocher.
func journalComposer(page dto.JournalPage) gomponents.Node {
	draft := page.Draft
	kind := draft.Kind
	if kind == "" {
		kind = domainjournal.KindNote
	}

	var erreur gomponents.Node
	if page.ComposerError != "" {
		erreur = P(Class("form-error"), Role("alert"), gomponents.Text(page.ComposerError))
	}

	kindBtn := func(value domainjournal.Kind, label string) gomponents.Node {
		return Button(
			Type("button"),
			Class("seg-btn"),
			Data("journal-kind", string(value)),
			gomponents.Attr("aria-pressed", boolToStr(value == kind)),
			gomponents.Text(label),
		)
	}

	selected := []string{}
	if draft.KBLink != "" {
		selected = append(selected, draft.KBLink)
	}

	return Form(
		Action("/journal/entry"),
		Method("post"),
		Class("journal-composer"),
		Data("journal-composer", "1"),
		H2(Class("composer-title"), gomponents.Text("Ajouter au journal d'aujourd'hui")),
		erreur,
		Div(Class("seg"), Role("group"), gomponents.Attr("aria-label", "Type d'entrée"),
			kindBtn(domainjournal.KindNote, "Note"),
			kindBtn(domainjournal.KindResolved, "Résolu"),
			kindBtn(domainjournal.KindTodo, "À suivre"),
		),
		Input(Type("hidden"), Name("kind"), Value(string(kind)), Data("journal-kind-input", "1")),
		Div(Class("field"),
			Label(For("journal-compose-content"), Class("sr-only"), gomponents.Text("Note (Markdown)")),
			Textarea(
				ID("journal-compose-content"),
				Name("content"),
				Rows("3"),
				Class("input textarea"),
				Placeholder("Ajouter une note, un résolu ou un point à suivre… (Markdown, [[ID]], collage d'images)"),
				gomponents.Attr("aria-label", "Note (Markdown)"),
				gomponents.Attr("data-image-paste"),
				gomponents.Text(draft.Content),
			),
		),
		Div(Class("composer-controls"),
			kbMultiSelect(page.KnownIDs, selected, draft.KBLink),
			Button(Type("submit"), Class("btn btn-primary"), gomponents.Text("Ajouter")),
		),
	)
}

// kbMultiSelect : sélecteur multi-KB déployable (bouton + panneau avec
// recherche et cases à cocher). Le premier ID coché est envoyé comme `kb`
// (KB principale) ; journal.js ajoute les suivants comme wikilinks [[ID]].
func kbMultiSelect(knownIDs, selected []string, single string) gomponents.Node {
	label := "Aucune KB liée"
	if len(selected) > 0 {
		label = strings.Join(selected, ", ")
	}
	seen := map[string]bool{}
	var options []gomponents.Node
	addOption := func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		checked := false
		for _, s := range selected {
			if s == id {
				checked = true
				break
			}
		}
		inputAttrs := []gomponents.Node{Type("checkbox"), Name("kb"), Value(id)}
		if checked {
			inputAttrs = append(inputAttrs, gomponents.Attr("checked"))
		}
		options = append(options, Label(Class("check-row"), Data("kb-option", id),
			Input(inputAttrs...),
			Span(Class("mono"), gomponents.Text(id)),
		))
	}
	for _, id := range knownIDs {
		addOption(id)
	}
	addOption(single)

	return Div(Class("kb-multiselect"), Data("kb-multiselect", "1"),
		Button(
			Type("button"),
			Class("btn btn-secondary kb-select-toggle"),
			Data("kb-toggle", "1"),
			gomponents.Attr("aria-expanded", "false"),
			gomponents.Attr("aria-controls", "composer-kb-panel"),
			Span(Class("kb-select-value"), Data("kb-select-value", "1"), gomponents.Text(label)),
			Span(Class("kb-select-caret"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("▾")),
		),
		Div(ID("composer-kb-panel"), Class("kb-select-panel"), gomponents.Attr("hidden"),
			Div(Class("search-box kb-select-search"),
				searchIconSVG(),
				Input(Type("search"), AutoComplete("off"), Placeholder("Rechercher une KB…"),
					Class("search-input"), Data("kb-search", "1"),
					gomponents.Attr("aria-label", "Rechercher une KB à lier")),
			),
			Div(Class("kb-select-options"), Role("group"), gomponents.Attr("aria-label", "KB liées"),
				gomponents.Group(options),
			),
			P(Class("kb-select-empty"), gomponents.Attr("hidden"), gomponents.Text("Aucune KB ne correspond.")),
		),
	)
}

// entriesSection : filtres d'historique (recherche texte + type) puis
// timeline groupée par date. Sans entrée, un état vide clair est rendu.
func entriesSection(entries []domainjournal.Day, knownIDs []string) []gomponents.Node {
	if len(entries) == 0 {
		return []gomponents.Node{
			Div(ID("journal-empty"), Class("empty-state"),
				P(Class("empty-title"), gomponents.Text("Pas encore d'entrée.")),
				P(Class("empty-desc"), gomponents.Text("La note du jour est le meilleur point de départ : écrivez votre première entrée ci-dessus.")),
			),
		}
	}

	rows := make([]gomponents.Node, 0, len(entries))
	for _, day := range entries {
		rows = append(rows, dayRow(day, knownIDs))
	}

	kindFilterBtn := func(value, label string) gomponents.Node {
		return Button(Type("button"), Class("seg-btn"), Data("journal-kind-filter", value),
			gomponents.Attr("aria-pressed", boolToStr(value == "")), gomponents.Text(label))
	}

	return []gomponents.Node{
		Div(Class("journal-history-head"),
			H2(Class("section-title"), gomponents.Text("Historique")),
			Div(Class("journal-filters"),
				Div(Class("search-box journal-search-box"),
					searchIconSVG(),
					Input(ID("journal-filter"), Type("search"), AutoComplete("off"),
						Placeholder("Rechercher dans l'historique…"),
						Class("search-input"), Data("journal-filter", "1"),
						gomponents.Attr("aria-label", "Rechercher dans l'historique du journal")),
					Button(Type("button"), Class("search-clear"), Data("journal-filter-clear", "1"), gomponents.Attr("aria-label", "Effacer la recherche"), gomponents.Attr("hidden"), gomponents.Text("×")),
				),
				Div(Class("seg"), Role("group"), gomponents.Attr("aria-label", "Filtrer par type"),
					kindFilterBtn("", "Tous"),
					kindFilterBtn(string(domainjournal.KindNote), "Note"),
					kindFilterBtn(string(domainjournal.KindResolved), "Résolu"),
					kindFilterBtn(string(domainjournal.KindTodo), "À suivre"),
				),
				Span(ID("journal-count"), Class("results-count tabular"), gomponents.Attr("role", "status"), gomponents.Text(strconv.Itoa(len(entries))+" jours")),
			),
		),
		Div(ID("journal-timeline"), Class("journal-timeline"), gomponents.Group(rows)),
		Div(ID("journal-no-results"), Class("empty-state"), gomponents.Attr("hidden"),
			P(Class("empty-title"), gomponents.Text("Aucune entrée ne correspond aux filtres.")),
		),
	}
}

// dayRow rend un jour de la timeline : date française, entrées (legacy
// compacte ou enrichie avec heure/type/KB liée), actions Ouvrir et
// suppression discrète avec confirmation inline.
func dayRow(day domainjournal.Day, knownIDs []string) gomponents.Node {
	kinds := map[string]bool{}
	itemNodes := make([]gomponents.Node, 0, len(day.Items))
	if day.Legacy() {
		entry := day.Items[0]
		kinds[string(domainjournal.KindNote)] = true
		itemNodes = append(itemNodes, Div(Class("journal-item"), Data("journal-item", "1"), Data("journal-kind", string(domainjournal.KindNote)),
			mdBody(entry.Content, knownIDs),
		))
	} else {
		for _, item := range day.Items {
			kind := item.Kind
			if kind == "" {
				kind = domainjournal.KindNote
			}
			kinds[string(kind)] = true
			itemNodes = append(itemNodes, Div(Class("journal-item"), Data("journal-item", "1"), Data("journal-kind", string(kind)),
				journalItemMeta(item),
				mdBody(item.Content, knownIDs),
			))
		}
	}
	kindList := make([]string, 0, len(kinds))
	for k := range kinds {
		kindList = append(kindList, k)
	}
	return Article(
		Class("journal-day"),
		Data("journal-day", "1"),
		Data("search", journalSearchKey(day)),
		Data("journal-kinds", strings.Join(kindList, " ")),
		Div(Class("journal-day-head"),
			Div(Class("journal-day-date"),
				A(Href("/journal/"+day.Date), Class("journal-date-link mono tabular"),
					Time(gomponents.Attr("datetime", day.Date), gomponents.Text(day.Date))),
				Span(Class("journal-date-fr"), gomponents.Text(formatDateFR(day.Date))),
				Span(Class("journal-day-count tabular"), gomponents.Text(strconv.Itoa(len(day.Items))+" entrée"+plural(len(day.Items)))),
			),
			Div(Class("journal-day-actions"),
				A(Href("/journal/"+day.Date), Class("btn btn-ghost btn-sm"), gomponents.Text("Ouvrir")),
				deleteJournalForm(day.Date),
			),
		),
		Div(Class("journal-day-items"), gomponents.Group(itemNodes)),
	)
}

func plural(n int) string {
	if n > 1 {
		return "s"
	}
	return ""
}

// journalItemMeta rend la ligne de métadonnées d'une entrée enrichie :
// heure, type (texte coloré, sans pilule), KB liée cliquable.
func journalItemMeta(item domainjournal.Item) gomponents.Node {
	var meta []gomponents.Node
	if item.Time != "" {
		meta = append(meta, Time(gomponents.Attr("datetime", item.Time), Class("journal-time mono tabular"), gomponents.Text(item.Time)))
	}
	kind := item.Kind
	if kind == "" {
		kind = domainjournal.KindNote
	}
	meta = append(meta, Span(Class("journal-kind journal-kind-"+string(kind)), gomponents.Text(kindLabel(kind))))
	if item.KBLink != "" {
		meta = append(meta, Span(Class("meta-sep"), gomponents.Text("·")),
			A(Href("/kb/detail?id="+url.QueryEscape(item.KBLink)), Class("tag-link mono"), gomponents.Text(item.KBLink)))
	}
	return Div(Class("journal-item-meta"), gomponents.Group(meta))
}

// deleteJournalForm : suppression d'un jour avec confirmation inline.
func deleteJournalForm(date string) gomponents.Node {
	return Form(
		Action("/journal/delete"),
		Method("post"),
		Class("delete-form delete-inline"),
		Input(Type("hidden"), Name("date"), Value(date)),
		Button(Type("submit"), Class("btn btn-ghost btn-sm danger-link"), Data("delete-trigger", "1"), gomponents.Text("Supprimer")),
		Span(Class("delete-confirm"), Data("delete-confirm", "1"), gomponents.Attr("hidden"),
			Span(Class("delete-confirm-text"), gomponents.Text("Supprimer la note du "+formatDateFR(date)+" ?")),
			Button(Type("submit"), Class("btn btn-danger btn-sm"), gomponents.Text("Confirmer")),
			Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("delete-cancel", "1"), gomponents.Text("Annuler")),
		),
	)
}

// journalKindBadge : type d'entrée en texte coloré (aucune pilule).
func journalKindBadge(kind domainjournal.Kind) gomponents.Node {
	if kind == "" {
		kind = domainjournal.KindNote
	}
	return Span(Class("journal-kind journal-kind-"+string(kind)), gomponents.Text(kindLabel(kind)))
}

func kindLabel(kind domainjournal.Kind) string {
	switch kind {
	case domainjournal.KindResolved:
		return "Résolu"
	case domainjournal.KindTodo:
		return "À suivre"
	default:
		return "Note"
	}
}

// journalSearchKey construit la clé de filtre d'un jour : date brute, date
// en clair puis contenu (3 premières lignes non vides par entrée).
func journalSearchKey(day domainjournal.Day) string {
	parts := []string{day.Date, formatDateFR(day.Date)}
	if day.Legacy() {
		parts = append(parts, firstNonEmptyLines(day.Items[0].Content, 3)...)
	} else {
		for _, item := range day.Items {
			parts = append(parts, item.Time, strings.ToLower(kindLabel(item.Kind)), item.KBLink)
			parts = append(parts, firstNonEmptyLines(item.Content, 3)...)
		}
	}
	return strings.TrimSpace(strings.ToLower(strings.Join(parts, " ")))
}

func firstNonEmptyLines(content string, limit int) []string {
	lines := []string{}
	for _, line := range strings.Split(content, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		lines = append(lines, line)
		if len(lines) == limit {
			break
		}
	}
	return lines
}

// formatDateFR affiche une date canonique en clair (« 3 novembre 2026 »).
func formatDateFR(date string) string {
	parts := strings.Split(date, "-")
	if len(parts) != 3 {
		return date
	}
	jour, err := strconv.Atoi(parts[2])
	if err != nil || jour < 1 || jour > 31 {
		return date
	}
	mois, err := strconv.Atoi(parts[1])
	if err != nil || mois < 1 || mois > len(moisFR) {
		return date
	}
	return strconv.Itoa(jour) + " " + moisFR[mois-1] + " " + parts[0]
}

var moisFR = []string{
	"janvier", "février", "mars", "avril", "mai", "juin",
	"juillet", "août", "septembre", "octobre", "novembre", "décembre",
}
