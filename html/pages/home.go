package pages

import (
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

	"grz/internal/application/dto"
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// firstLine retourne la première ligne non vide d'un texte (résumé court).
func firstLine(text string) string {
	for _, line := range strings.Split(text, "\n") {
		if strings.TrimSpace(line) != "" {
			return line
		}
	}
	return ""
}

// cardPreviewFor dérive le titre/extrait d'une KB : un Titre explicite
// (mode Note libre) prime, sinon la première ligne de l'Erreur (trace brute
// jamais nettoyée), sinon le repli Notes nettoyé.
func cardPreviewFor(k kb.KB) CardPreview {
	preview := PlainCardPreview(k.Erreur, k.Notes)
	if titre := strings.TrimSpace(k.Titre); titre != "" {
		preview.Title = titre
		preview.Fallback = false
	}
	return preview
}

// cardTitle retourne le titre affiché sur une carte KB.
func cardTitle(k kb.KB) (titre string, fallback bool) {
	preview := cardPreviewFor(k)
	return preview.Title, preview.Fallback
}

// cardExcerpt retourne l'extrait texte brut (ligne après le titre) de la carte.
func cardExcerpt(k kb.KB) string {
	return cardPreviewFor(k).Excerpt
}

// CardTitleFor expose le titre carte aux adapters (palette de commandes).
func CardTitleFor(k kb.KB) string {
	titre, _ := cardTitle(k)
	return titre
}

// searchText construit la clé de recherche d'une fiche : ID, titre/symptôme
// (première ligne de l'Erreur ou Titre explicite), T-codes et tags, en
// minuscules.
func searchText(k kb.KB) string {
	titre, _ := cardTitle(k)
	parts := []string{k.ID, titre}
	if len(k.TCodes) > 0 {
		parts = append(parts, strings.Join(k.TCodes, " "))
	}
	if codes := displayTCodes(k); len(codes) > 0 {
		parts = append(parts, strings.Join(codes, " "))
	}
	parts = append(parts, strings.Join(k.Tags, " "))
	return strings.ToLower(strings.Join(parts, " "))
}

// moduleKB retourne le module affiché : le texte libre saisi tel quel
// (aucun préfixe ajouté), sinon le repli dérivé des tags.
func moduleKB(k kb.KB) string {
	if m := kb.NormalizeModule(k.Module); m != "" {
		return m
	}
	return moduleSAP(k.Tags)
}

// sortAttrs attrs de tri partagés entre carte, ligne de liste et tableau.
func sortAttrs(k kb.KB) []gomponents.Node {
	titre, _ := cardTitle(k)
	modified := "0"
	if !k.Modified.IsZero() {
		modified = strconv.FormatInt(k.Modified.Unix(), 10)
	}
	return []gomponents.Node{
		Data("sort-id", strings.ToLower(k.ID)),
		Data("sort-module", strings.ToLower(moduleKB(k))),
		Data("sort-title", strings.ToLower(titre)),
		Data("sort-tag", strings.ToLower(firstTagOrNull(k))),
		Data("sort-tcodes", strings.ToLower(strings.Join(displayTCodes(k), " "))),
		Data("sort-modified", modified),
	}
}

// completenessStatus retourne complete/incomplete pour les attributs data-*
// et le libellé français correspondant.
func completeness(k kb.KB) (status, label string) {
	if kb.IsComplete(k) {
		return "complete", "Complète"
	}
	return "incomplete", "À compléter"
}

// kbStats agrège les compteurs de la barre de synthèse.
type kbStats struct {
	fiches     int
	complete   int
	incomplete int
	tags       int
}

func countKBStats(kbs []kb.KB) kbStats {
	stats := kbStats{fiches: len(kbs)}
	seenTags := map[string]bool{}
	for _, k := range kbs {
		if kb.IsComplete(k) {
			stats.complete++
		} else {
			stats.incomplete++
		}
		for _, tag := range k.Tags {
			if !seenTags[tag] {
				seenTags[tag] = true
				stats.tags++
			}
		}
	}
	return stats
}

// HomeOptions porte les paramètres de rendu de la vue Fiches KB : filtre
// tag serveur, filtre « sans tag », et détail initial du lecteur (split).
type HomeOptions struct {
	FilterTags    []string
	Untagged      bool
	InitialDetail *dto.KBDetail
}

// PageAccueil affiche la vue Fiches KB (signature historique pour les
// appelants simples) : split par défaut, grille et tableau disponibles.
func PageAccueil(currentPath string, kbs []kb.KB, filtreTags ...string) gomponents.Node {
	return PageAccueilWith(currentPath, kbs, HomeOptions{FilterTags: kb.NormalizeTagFilter(filtreTags)})
}

// PageAccueilWith affiche la vue Fiches KB complète : barre d'outils
// (filtre live, état segmenté, tri, bascule Split/Grille/Tableau), liste
// split + lecteur, grille de cartes et tableau dense. Le lecteur est
// alimenté sans rechargement par GET /kb/panel?id=… (kb.js) ; sans
// JavaScript, chaque item reste un lien natif vers /kb/detail.
func PageAccueilWith(currentPath string, kbs []kb.KB, opts HomeOptions) gomponents.Node {
	filterTags := kb.NormalizeTagFilter(opts.FilterTags)
	hasFiltre := len(filterTags) > 0 || opts.Untagged
	pageKBs := kbs
	if opts.Untagged {
		untagged := make([]kb.KB, 0, len(kbs))
		for _, k := range kbs {
			if len(k.Tags) == 0 {
				untagged = append(untagged, k)
			}
		}
		pageKBs = untagged
	}

	crumbs := append([]string{}, filterTags...)
	if opts.Untagged {
		crumbs = append(crumbs, "Sans tag")
	}

	stats := countKBStats(pageKBs)
	content := []gomponents.Node{
		H1(Class("sr-only"), gomponents.Text("Fiches KB")),
	}

	if len(pageKBs) > 0 {
		content = append(content, kbToolbar(stats, filterTags, opts.Untagged))
	}

	switch {
	case len(pageKBs) == 0 && hasFiltre:
		label := strings.Join(filterTags, ", ")
		if opts.Untagged {
			label = "Sans tag"
		}
		content = append(content, Div(Class("empty-state"),
			P(Class("empty-title"), gomponents.Text("Aucune fiche pour « "+label+" ».")),
			P(Class("empty-desc"), gomponents.Text("Aucune fiche ne correspond à ce filtre. Réinitialisez les filtres ou créez une fiche.")),
			Div(Class("empty-actions"),
				A(Href("/"), Class("btn btn-secondary"), gomponents.Text("Réinitialiser les filtres")),
				A(Href("/kb/new"), Class("btn btn-primary"), gomponents.Text("Nouvelle fiche")),
			),
		))
	case len(pageKBs) == 0:
		content = append(content, Div(ID("kb-empty"), Class("empty-state"),
			P(Class("empty-title"), gomponents.Text("Aucune KB enregistrée.")),
			P(Class("empty-desc"), gomponents.Text("Déposez votre première fiche d'incident SAP/ERP pour capitaliser symptômes, cause et résolution.")),
			Div(Class("empty-actions"),
				A(Href("/kb/new"), Class("btn btn-primary"), gomponents.Text("Nouvelle fiche")),
			),
		))
		// Le workspace reste présent (masqué) : les articles locaux FSA
		// s'y injectent et le révèlent dès qu'un dossier est connecté.
		content = append(content, Div(ID("kb-workspace-host"), gomponents.Attr("hidden"),
			kbWorkspace(nil, nil, false)))
	default:
		content = append(content, kbWorkspace(pageKBs, opts.InitialDetail, hasFiltre))
		content = append(content, noResultsBlock())
	}

	return layoutWithCrumbs("Nodus - Fiches KB", currentPath, crumbs, content)
}

// countLabel accorde le libellé d'une métrique (singulier seulement pour 1).
func countLabel(n int, singular, plural string) string {
	if n == 1 {
		return "1 " + singular
	}
	return strconv.Itoa(n) + " " + plural
}

// kbToolbar rend la barre d'outils de la vue Fiches KB : filtre live,
// contrôle segmenté d'état (vrai filtre interactif), tri, bascule de vue.
func kbToolbar(stats kbStats, filterTags []string, untagged bool) gomponents.Node {
	statusBtn := func(value, label string, count int, pressed bool) gomponents.Node {
		return Button(
			Type("button"),
			Class("seg-btn"),
			Data("status-filter", value),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			Span(gomponents.Text(label)),
			Span(Class("seg-count tabular"), gomponents.Text(strconv.Itoa(count))),
		)
	}
	viewBtn := func(target, label string, pressed bool, icon gomponents.Node) gomponents.Node {
		return Button(
			Type("button"),
			Class("seg-btn"),
			Data("view-target", target),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			gomponents.Attr("title", label),
			gomponents.Attr("aria-label", "Vue "+label),
			icon,
			Span(Class("seg-label"), gomponents.Text(label)),
		)
	}
	option := func(value, label string, selected bool) gomponents.Node {
		attrs := []gomponents.Node{Value(value), gomponents.Text(label)}
		if selected {
			attrs = append(attrs, gomponents.Attr("selected"))
		}
		return gomponents.El("option", attrs...)
	}

	note := "toutes les fiches"
	switch {
	case untagged:
		note = "sans tag"
	case len(filterTags) > 0:
		note = "tag : " + strings.Join(filterTags, " · ")
	}
	resetHidden := " hidden"
	if len(filterTags) > 0 || untagged {
		resetHidden = ""
	}

	return gomponents.Group([]gomponents.Node{
		Div(Class("kb-toolbar"),
			Div(Class("search-box kb-filter-box"),
				searchIconSVG(),
				Input(
					ID("kb-filter"),
					Type("search"),
					AutoComplete("off"),
					Placeholder("Filtrer par ID, message, tag ou T-code…"),
					gomponents.Attr("aria-label", "Filtrer les fiches"),
					Class("search-input"),
					Data("kb-filter", "1"),
				),
				Button(Type("button"), Class("search-clear"), Data("kb-filter-clear", "1"), gomponents.Attr("aria-label", "Effacer le filtre"), gomponents.Attr("hidden"), gomponents.Text("×")),
			),
			Div(Class("seg"), Role("group"), gomponents.Attr("aria-label", "Filtrer par état"),
				statusBtn("all", "Toutes", stats.fiches, true),
				statusBtn("complete", "Complètes", stats.complete, false),
				statusBtn("incomplete", "À compléter", stats.incomplete, false),
			),
			Select(
				ID("kb-sort"),
				Name("sort"),
				Class("select"),
				gomponents.Attr("aria-label", "Trier les fiches"),
				option("recent", "Plus récentes", true),
				option("old", "Plus anciennes", false),
				option("id", "Identifiant", false),
				option("module", "Module", false),
				option("title", "Titre", false),
			),
			Div(Class("seg view-switch"), Role("group"), gomponents.Attr("aria-label", "Mode d'affichage"),
				viewBtn("split", "Côte à côte", true, iconSplit(14)),
				viewBtn("grid", "Grille", false, iconGrid(14)),
				viewBtn("table", "Tableau", false, iconTable(14)),
			),
		),
		Div(Class("results-line"),
			Span(ID("kb-count"), Class("results-count tabular"), gomponents.Attr("role", "status"), gomponents.Text(countLabel(stats.fiches, "fiche affichée", "fiches affichées"))),
			Span(Class("results-sep"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("·")),
			Span(ID("kb-filter-note"), Class("results-note"), gomponents.Text(note)),
			A(Href("/"), ID("kb-reset"), Class("reset-link"), Data("kb-reset", "1"), gomponents.If(resetHidden != "", gomponents.Attr("hidden")), gomponents.Text("Réinitialiser")),
			A(Href("/kb/search"), Class("results-advanced"), gomponents.Text("Recherche avancée")),
		),
	})
}

func iconSplit(size int) gomponents.Node {
	return svgIcon(size, "M4 5h16v14H4z", "M12 5v14")
}

func iconGrid(size int) gomponents.Node {
	return svgIcon(size, "M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z")
}

func iconTable(size int) gomponents.Node {
	return svgIcon(size, "M4 5h16v14H4z", "M4 10h16M4 15h16M10 5v14")
}

// kbWorkspace rend les trois vues (Split, Grille, Tableau) dans un même
// conteneur ; data-kb-view pilote l'affichage (Split par défaut).
func kbWorkspace(kbs []kb.KB, initial *dto.KBDetail, serverFilter bool) gomponents.Node {
	listItems := make([]gomponents.Node, 0, len(kbs))
	gridCards := make([]gomponents.Node, 0, len(kbs))
	tableRows := make([]gomponents.Node, 0, len(kbs))
	for _, k := range kbs {
		listItems = append(listItems, kbListItem(k))
		gridCards = append(gridCards, kbCard(k))
		tableRows = append(tableRows, kbTableRow(k))
	}

	reader := emptyReaderPrompt()
	if initial != nil {
		reader = kbReaderPanel(*initial)
	}

	return Div(
		ID("kb-workspace"),
		Class("kb-workspace"),
		Data("kb-view", "split"),
		gomponents.If(serverFilter, Data("server-filter", "1")),
		Section(Class("kb-list-pane"), gomponents.Attr("aria-label", "Liste des fiches"),
			Div(ID("kb-list"), Class("kb-list"), gomponents.Group(listItems)),
		),
		Section(Class("kb-reader-pane"), gomponents.Attr("aria-label", "Lecteur de la fiche"),
			Div(ID("kb-reader-host"), Class("kb-reader-host"), reader),
		),
		Section(Class("kb-grid-pane"), gomponents.Attr("aria-label", "Fiches en grille"),
			Div(ID("kb-grid"), Class("kb-grid"), gomponents.Group(gridCards)),
		),
		Section(Class("kb-table-pane"), gomponents.Attr("aria-label", "Fiches en tableau"),
			kbTable(tableRows),
		),
	)
}

// emptyReaderPrompt est affiché dans le lecteur split avant chargement.
func emptyReaderPrompt() gomponents.Node {
	return Div(Class("reader-empty"),
		iconBook(24),
		P(Class("empty-title"), gomponents.Text("Sélectionnez une fiche")),
		P(Class("empty-desc"), gomponents.Text("Le détail s'affiche ici sans quitter la liste.")),
	)
}

// kbItemAttrs : attributs communs aux trois représentations d'une fiche
// (data-search, état, tri, ouverture lecteur/tiroir).
func kbItemAttrs(k kb.KB) []gomponents.Node {
	status, _ := completeness(k)
	nodes := []gomponents.Node{
		Data("kb-item", "1"),
		Data("kb-open", k.ID),
		Data("search", searchText(k)),
		Data("status", status),
	}
	return append(nodes, sortAttrs(k)...)
}

// kbListItem rend une ligne de la liste split (lien natif + data-kb-open
// pour le chargement sans rechargement dans le lecteur).
func kbListItem(k kb.KB) gomponents.Node {
	titre, fallback := cardTitle(k)
	status, statusLabel := completeness(k)
	meta := []gomponents.Node{
		Span(Class("kb-meta-id"), gomponents.Text(k.ID)),
	}
	if module := moduleKB(k); module != "" {
		meta = append(meta, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-meta-module"), gomponents.Text(module)))
	}
	if len(k.Tags) > 0 {
		meta = append(meta, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-meta-tag"), gomponents.Text(k.Tags[0])))
	}
	titleClass := "kb-item-title"
	if fallback {
		titleClass += " is-fallback"
	}
	attrs := append([]gomponents.Node{
		Href("/kb/detail?id=" + url.QueryEscape(k.ID)),
		Class("kb-item"),
		Data("kb-item-link", "1"),
	}, kbItemAttrs(k)...)
	head := []gomponents.Node{
		Span(Class("kb-item-meta"), gomponents.Group(meta)),
	}
	if !k.Modified.IsZero() {
		head = append(head, Span(Class("kb-item-date tabular"), gomponents.Text(k.Modified.Format("2006-01-02"))))
	}
	attrs = append(attrs, Span(Class("kb-item-head"), gomponents.Group(head)))
	attrs = append(attrs, Span(Class(titleClass), gomponents.Text(titre)))
	footer := []gomponents.Node{
		Span(Class("kb-state kb-state-"+status), gomponents.Text(statusLabel)),
	}
	if codes := displayTCodes(k); len(codes) > 0 {
		footer = append(footer, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-item-tcode mono"), gomponents.Text(codes[0])))
	}
	attrs = append(attrs, Span(Class("kb-item-foot"), gomponents.Group(footer)))
	return gomponents.El("a", attrs...)
}

// kbCard rend une carte sobre de la vue Grille : en-tête id · date, titre
// (2 lignes max), extrait, pied séparé par un filet avec métadonnées en
// texte nu et état. La carte entière est un lien (aucun <a> imbriqué).
func kbCard(k kb.KB) gomponents.Node {
	titre, fallback := cardTitle(k)
	status, statusLabel := completeness(k)
	attrs := append([]gomponents.Node{
		Href("/kb/detail?id=" + url.QueryEscape(k.ID)),
		Class("kb-card"),
		Data("kb-card", "1"),
	}, kbItemAttrs(k)...)
	head := []gomponents.Node{Span(Class("kb-meta-id"), gomponents.Text(k.ID))}
	if module := moduleKB(k); module != "" {
		head = append(head, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-card-module"), gomponents.Text(module)))
	}
	if !k.Modified.IsZero() {
		head = append(head, Span(Class("kb-card-date tabular"), gomponents.Text(k.Modified.Format("2006-01-02"))))
	}
	attrs = append(attrs, Span(Class("kb-card-head"), gomponents.Group(head)))
	titleClass := "kb-card-title"
	if fallback {
		titleClass += " is-fallback"
	}
	attrs = append(attrs, Span(Class(titleClass), gomponents.Text(titre)))
	if excerpt := cardExcerpt(k); excerpt != "" {
		attrs = append(attrs, Span(Class("kb-card-excerpt"), gomponents.Text(excerpt)))
	}
	foot := []gomponents.Node{
		Span(Class("kb-state kb-state-"+status), gomponents.Text(statusLabel)),
	}
	if len(k.Tags) > 0 {
		foot = append(foot, Span(Class("meta-sep"), gomponents.Text("·")))
		for i, tag := range k.Tags {
			if i > 0 {
				foot = append(foot, Span(Class("meta-sep"), gomponents.Text("·")))
			}
			foot = append(foot, Span(Class("kb-card-tag mono"), gomponents.Text(tag)))
		}
	}
	if codes := displayTCodes(k); len(codes) > 0 {
		foot = append(foot, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-card-tcode mono"), gomponents.Text(strings.Join(codes, " "))))
	}
	attrs = append(attrs, Span(Class("kb-card-foot"), gomponents.Group(foot)))
	return gomponents.El("a", attrs...)
}

// noResultsBlock rend le bloc « aucun résultat » du filtre live.
func noResultsBlock() gomponents.Node {
	return Div(ID("kb-no-results"), Class("empty-state"), gomponents.Attr("hidden"),
		P(Class("empty-title"), gomponents.Text("Aucune fiche ne correspond à votre recherche.")),
		P(Class("empty-desc"), gomponents.Text("Modifiez le filtre ou réinitialisez les critères.")),
	)
}

// cardTagChip : conservé pour compatibilité interne (tag en texte nu).
func cardTagChip(tag string) gomponents.Node {
	return A(Href("/?tag="+url.QueryEscape(tag)),
		Class("tag-link mono"),
		gomponents.Text(tag))
}

// afterFirstLine retourne les lignes suivant la première ligne non vide.
func afterFirstLine(text string) string {
	lines := strings.Split(text, "\n")
	seen := false
	for i, line := range lines {
		if strings.TrimSpace(line) != "" {
			if seen {
				return strings.Join(lines[i:], "\n")
			}
			seen = true
		}
	}
	return ""
}

// excerpt tronque un texte et ajoute "..." si besoin.
func excerpt(text string, max int) string {
	first := firstLine(text)
	r := []rune(first)
	if len(r) <= max {
		return first
	}
	return string(r[:max]) + "..."
}

// tagCounts compte les KB portant chaque tag.
func tagCounts(kbs []kb.KB) map[string]int {
	counts := map[string]int{}
	for _, k := range kbs {
		seen := map[string]bool{}
		for _, tag := range k.Tags {
			if seen[tag] {
				continue
			}
			seen[tag] = true
			counts[tag]++
		}
	}
	return counts
}

// allTags retourne les tags distincts des KB, triés.
func allTags(kbs []kb.KB) []string {
	seen := map[string]bool{}
	var tags []string
	for _, k := range kbs {
		for _, tag := range k.Tags {
			if !seen[tag] {
				seen[tag] = true
				tags = append(tags, tag)
			}
		}
	}
	sort.Strings(tags)
	return tags
}

// filtreURLAvec construit l'URL du filtre avec le tag ajouté.
func filtreURLAvec(tags []string, ajoute string) string {
	all := append(slices.Clone(tags), ajoute)
	return "/?" + url.Values{"tag": all}.Encode()
}

// filtreURLSans construit l'URL du filtre sans le tag retiré.
func filtreURLSans(tags []string, retire string) string {
	rest := make([]string, 0, len(tags))
	for _, tag := range tags {
		if tag != retire {
			rest = append(rest, tag)
		}
	}
	if len(rest) == 0 {
		return "/"
	}
	return "/?" + url.Values{"tag": rest}.Encode()
}
