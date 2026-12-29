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

// PageJournal affiche la page journal (inspirée Logseq) : la note du jour —
// créable en un clic quand elle n'existe pas, ouvrable sinon —, le composeur
// enrichi (note + type + KB liée) puis la liste des jours du plus récent au
// plus ancien, filtrable par la recherche fuzzy partagée (100 % client).
func PageJournal(currentPath string, page dto.JournalPage) gomponents.Node {
	content := []gomponents.Node{
		Div(Class("max-w-[1600px] mx-auto px-6 py-8 flex items-center justify-between gap-4 flex-wrap"),
			H1(Class("text-2xl font-semibold tracking-tight text-g-hi"), gomponents.Text("Journal")),
			Div(Class("flex items-center gap-2"),
				A(Href("/journal/new"),
					Class("nord-btn-primary"),
					gomponents.Text("Nouvelle entrée"),
				),
				A(Href("/"),
					Class("nord-btn-secondary"),
					gomponents.Text("Retour"),
				),
			),
		),
		Div(Class("max-w-[1600px] mx-auto px-6 pb-8 space-y-4"), gomponents.Group(append(
			[]gomponents.Node{
				todayCard(page.Today, page.TodayExists),
				journalComposer(page),
			},
			entriesSection(page.Entries, page.KnownIDs)...,
		))),
	}

	// Le composeur accepte le collage/glisser-déposer d'images sur son textarea.
	content = append(content, imagePasteScriptNode())
	return layout("Journal", currentPath, content)
}

// todayCard : la note du jour — lien « Ouvrir » vers sa fiche si elle
// existe, sinon bouton principal vers le formulaire (date du jour
// préselectionnée côté serveur).
func todayCard(today string, todayExists bool) gomponents.Node {
	var action gomponents.Node
	if todayExists {
		action = A(Href("/journal/"+today),
			Class("nord-btn-primary"),
			gomponents.Text("Ouvrir la note du jour"),
		)
	} else {
		action = A(Href("/journal/new"),
			Class("nord-btn-primary"),
			gomponents.Text("Créer la note du jour"),
		)
	}
	var titre gomponents.Node
	if today != "" {
		titre = Time(gomponents.Attr("datetime", today), gomponents.Text(formatDateFR(today)))
	} else {
		titre = gomponents.Text("Note du jour")
	}
	return Div(Class("bg-g-widget rounded-xl border border-g-border p-6 flex items-center justify-between gap-4 flex-wrap"),
		Div(Class("space-y-1"),
			P(Class("text-[11px] uppercase tracking-wider text-g-text"), gomponents.Text("Aujourd'hui")),
			H2(Class("text-sm font-semibold text-g-hi font-mono tabular-nums"), titre),
		),
		action,
	)
}

// journalComposer rend le composeur inline en tête de page : contenu
// markdown (collage d'images), type (Note / Résolu / À suivre), KB liée
// optionnelle et bouton Ajouter. La date et l'heure sont fournies par
// l'adaptateur serveur.
func journalComposer(page dto.JournalPage) gomponents.Node {
	draft := page.Draft
	kind := draft.Kind
	if kind == "" {
		kind = domainjournal.KindNote
	}

	var erreur gomponents.Node
	if page.ComposerError != "" {
		erreur = P(Class("text-xs text-g-negative-text font-semibold"),
			gomponents.Attr("role", "alert"),
			gomponents.Text(page.ComposerError),
		)
	}

	return Form(
		Action("/journal/entry"),
		Method("post"),
		Class("bg-g-widget rounded-xl border border-g-border p-5 space-y-3"),
		H2(Class("text-sm font-semibold text-g-hi"), gomponents.Text("Ajouter au journal d'aujourd'hui")),
		erreur,
		Div(Class("space-y-1"),
			Label(For("journal-compose-content"), Class("block text-xs font-medium text-g-text"),
				gomponents.Text("Note (markdown) :")),
			Textarea(
				ID("journal-compose-content"),
				Name("content"),
				Rows("3"),
				Class("nord-input block w-full text-sm placeholder-g-text"),
				Placeholder("Ajouter une note, un résolu ou un point à suivre…"),
				gomponents.Attr("data-image-paste"),
				gomponents.Text(draft.Content),
			),
		),
		Div(Class("flex flex-wrap items-center gap-2"),
			Select(
				Name("kind"),
				ID("journal-compose-kind"),
				Class("nord-input nord-select text-xs"),
				gomponents.Attr("aria-label", "Type d'entrée"),
				gomponents.Group(kindOptions(kind)),
			),
			Select(
				Name("kb"),
				ID("journal-compose-kb"),
				Class("nord-input nord-select text-xs"),
				gomponents.Attr("aria-label", "KB liée"),
				gomponents.Group(kbOptions(page.KnownIDs, draft.KBLink)),
			),
			Button(Type("submit"), Class("nord-btn-primary"), gomponents.Text("Ajouter")),
		),
	)
}

// kindOptions rend les options du sélecteur de type avec la valeur courante
// sélectionnée.
func kindOptions(selected domainjournal.Kind) []gomponents.Node {
	options := []struct {
		value domainjournal.Kind
		label string
	}{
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

// kbOptions rend le sélecteur « Aucune KB liée » suivi des KB existantes.
// La KB sélectionnée hors liste (KB supprimée entre-temps) est conservée pour
// ne pas perdre la métadonnée à l'édition.
func kbOptions(knownIDs []string, selected string) []gomponents.Node {
	nodes := []gomponents.Node{
		Option(
			Value(""),
			gomponents.If(selected == "", gomponents.Attr("selected")),
			gomponents.Text("Aucune KB liée"),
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

// entriesSection rassemble la partie « entrées » : barre de recherche fuzzy
// partagée + liste indexée (data-search par jour) + état « aucun résultat »
// + script client quand des entrées existent ; sans entrée, un état vide
// clair (ni barre ni script : rien à filtrer).
func entriesSection(entries []domainjournal.Day, knownIDs []string) []gomponents.Node {
	if len(entries) == 0 {
		return []gomponents.Node{emptyEntriesCard()}
	}

	var rows []gomponents.Node
	for _, day := range entries {
		rows = append(rows, dayRow(day, knownIDs))
	}

	return []gomponents.Node{
		Div(Class("flex flex-wrap items-center gap-2"),
			searchField("journal-search", "journal-search-count", "journal-no-results",
				"Rechercher une entrée… (touche / pour filtrer)",
				"Aucune entrée correspondant à", false),
			A(Href("/journal/search"),
				Class("nord-btn-secondary shrink-0"),
				gomponents.Text("Recherche avancée"),
			),
		),
		Div(Class("bg-g-widget rounded-xl border border-g-border px-6 py-4"),
			H2(Class("text-sm font-semibold text-g-hi pb-2"), gomponents.Text("Entrées précédentes")),
			Div(Class("divide-y divide-g-sep"), gomponents.Group(rows)),
		),
		noResultsBlock("journal-no-results", ""),
		searchScriptNode(),
	}
}

// emptyEntriesCard reprend l'ancien état vide de la liste d'entrées.
func emptyEntriesCard() gomponents.Node {
	return Div(Class("nord-surface p-8 text-center"),
		P(Class("text-g-text"),
			gomponents.Text("Pas encore d'entrée : la note du jour est le meilleur point de départ.")),
	)
}

// dayRow liste un jour : une entrée legacy reste une ligne compacte sans
// heure ni badge superflu ; un jour enrichi groupe ses entrées par heure et
// type. La clé data-search alimente le filtre fuzzy client.
func dayRow(day domainjournal.Day, knownIDs []string) gomponents.Node {
	if day.Legacy() {
		entry := day.Items[0]
		return Div(Data("search", journalSearchKey(day)),
			Class("py-3 px-2 -mx-2 rounded-md flex items-start gap-3 hover:bg-g-block transition-colors"),
			A(Href("/journal/"+day.Date),
				Class("font-mono text-xs text-g-accent-text font-semibold tabular-nums hover:underline shrink-0"),
				Time(gomponents.Attr("datetime", day.Date), gomponents.Text(day.Date)),
			),
			Div(Class("text-g-text text-xs flex-1 min-w-0"),
				mdBody(entry.Content, knownIDs),
			),
		)
	}

	items := make([]gomponents.Node, 0, len(day.Items))
	for _, item := range day.Items {
		items = append(items, journalItemRow(item, knownIDs))
	}
	return Div(Data("search", journalSearchKey(day)),
		Class("py-4 px-2 -mx-2 rounded-md space-y-2 hover:bg-g-block transition-colors"),
		Div(Class("flex items-center gap-3 flex-wrap"),
			A(Href("/journal/"+day.Date),
				Class("font-mono text-sm text-g-accent-text font-semibold tabular-nums hover:underline"),
				Time(gomponents.Attr("datetime", day.Date), gomponents.Text(day.Date)),
			),
			Span(Class("text-xs text-g-text"), gomponents.Text(formatDateFR(day.Date))),
		),
		Div(Class("space-y-2"), gomponents.Group(items)),
	)
}

// journalItemRow rend une entrée enrichie : heure tabular-nums éventuelle,
// badge de type coloré + icône, KB liée cliquable, contenu markdown résolu
// contre les IDs connus.
func journalItemRow(item domainjournal.Item, knownIDs []string) gomponents.Node {
	var meta []gomponents.Node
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
	return Div(Class("space-y-1.5"),
		gomponents.Attr("data-journal-kind", string(item.Kind)),
		Div(Class("flex items-center gap-2 flex-wrap"), gomponents.Group(meta)),
		mdBody(item.Content, knownIDs),
	)
}

// journalKindBadge rend le badge de type d'une entrée : neutre pour Note,
// vert accessible pour Résolu, jaune pour À suivre, avec une icône
// décorative (aria-hidden).
func journalKindBadge(kind domainjournal.Kind) gomponents.Node {
	if kind == "" {
		kind = domainjournal.KindNote
	}
	label := kindLabel(kind)
	classes := "inline-flex items-center gap-1 rounded border px-1.5 py-0.5 text-[11px] font-semibold"
	var icon gomponents.Node
	switch kind {
	case domainjournal.KindResolved:
		classes += " border-g-positive text-g-positive-text bg-g-block"
		icon = gomponents.El("svg",
			Class("w-3 h-3"),
			gomponents.Attr("viewBox", "0 0 24 24"),
			gomponents.Attr("aria-hidden", "true"),
			gomponents.Attr("fill", "none"),
			gomponents.Attr("stroke", "currentColor"),
			gomponents.Attr("stroke-width", "2"),
			gomponents.Attr("stroke-linecap", "round"),
			gomponents.Attr("stroke-linejoin", "round"),
			gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "9")),
			gomponents.El("path", gomponents.Attr("d", "m8 12 3 3 5-6")),
		)
	case domainjournal.KindTodo:
		classes += " border-g-warning text-g-warning bg-g-block"
		icon = gomponents.El("svg",
			Class("w-3 h-3"),
			gomponents.Attr("viewBox", "0 0 24 24"),
			gomponents.Attr("aria-hidden", "true"),
			gomponents.Attr("fill", "none"),
			gomponents.Attr("stroke", "currentColor"),
			gomponents.Attr("stroke-width", "2"),
			gomponents.Attr("stroke-linecap", "round"),
			gomponents.Attr("stroke-linejoin", "round"),
			gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "9")),
			gomponents.El("path", gomponents.Attr("d", "M12 7v5l3 2")),
		)
	default:
		classes += " border-g-border text-g-text bg-g-block"
		icon = gomponents.El("svg",
			Class("w-3 h-3"),
			gomponents.Attr("viewBox", "0 0 24 24"),
			gomponents.Attr("aria-hidden", "true"),
			gomponents.Attr("fill", "none"),
			gomponents.Attr("stroke", "currentColor"),
			gomponents.Attr("stroke-width", "2"),
			gomponents.Attr("stroke-linecap", "round"),
			gomponents.El("path", gomponents.Attr("d", "M5 12h14")),
			gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "2")),
		)
	}
	return Span(Class(classes),
		gomponents.Attr("data-kind", string(kind)),
		icon,
		gomponents.Text(label),
	)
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
// en clair puis le contenu (3 premières lignes non vides pour une note legacy,
// afin de garder le DOM léger et la clé stable ; pour un jour enrichi,
// heure/type/KB liée + 3 premières lignes non vides de chaque entrée). Tout
// est en minuscules, comme l'index des KB.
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

// formatDateFR affiche une date canonique en clair (« 3 novembre 2026 ») ;
// toute valeur non canonique est rendue brute (jamais d'index hors bornes).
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
