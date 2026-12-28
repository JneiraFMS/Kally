package pages

import (
	"fmt"
	"net/url"
	"slices"
	"sort"
	"strconv"
	"strings"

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

// cardTitle retourne le titre affiché sur une carte KB. La première ligne de
// l'erreur fait foi ; pour une fiche sans titre (KB libre, fiche de cheatsheet
// sans Erreur), on retombe en italique sur la première ligne des notes, puis
// sur « Sans titre renseigné ».
func cardTitle(k kb.KB) (titre string, fallback bool) {
	if t := firstLine(k.Erreur); t != "" {
		return t, false
	}
	if t := firstLine(k.Notes); t != "" {
		return t, true
	}
	return "Sans titre renseigné", true
}

// cardExcerpt retourne l'extrait (lignes après le titre) de la carte.
func cardExcerpt(k kb.KB) string {
	var rest string
	if firstLine(k.Erreur) != "" {
		rest = afterFirstLine(k.Erreur)
	} else {
		rest = afterFirstLine(k.Notes)
	}
	if rest == "" {
		return ""
	}
	return excerpt(rest, 140)
}

// searchText construit la clé de recherche fuzzy d'une KB : ID, titre (ou
// repli), T-codes dérivés et tags, tout en minuscules. Elle est embarquée
// dans l'attribut data-search de chaque carte pour que le filtrage se fasse
// 100 % côté client (aucun aller-retour réseau à la frappe).
func searchText(k kb.KB) string {
	titre, _ := cardTitle(k)
	parts := []string{k.ID, titre}
	if codes := kBTcodes(k); len(codes) > 0 {
		parts = append(parts, strings.Join(codes, " "))
	}
	parts = append(parts, strings.Join(k.Tags, " "))
	return strings.ToLower(strings.Join(parts, " "))
}

// sortKey attrs de tri partagés entre carte et ligne de tableau.
func sortAttrs(k kb.KB) []gomponents.Node {
	titre, _ := cardTitle(k)
	modified := "0"
	if !k.Modified.IsZero() {
		modified = strconv.FormatInt(k.Modified.Unix(), 10)
	}
	return []gomponents.Node{
		Data("sort-id", strings.ToLower(k.ID)),
		Data("sort-module", strings.ToLower(moduleSAP(k.Tags))),
		Data("sort-title", strings.ToLower(titre)),
		Data("sort-tag", strings.ToLower(firstTagOrNull(k))),
		Data("sort-tcodes", strings.ToLower(strings.Join(kBTcodes(k), " "))),
		Data("sort-modified", modified),
	}
}

// kbStats agrège les compteurs affichés dans le masthead de l'accueil.
type kbStats struct {
	fiches    int
	tags      int
	modulated int
	withTCode int
}

func countKBStats(kbs []kb.KB) kbStats {
	stats := kbStats{fiches: len(kbs), tags: len(allTags(kbs))}
	for _, k := range kbs {
		if moduleSAP(k.Tags) != "" {
			stats.modulated++
		}
		if len(kBTcodes(k)) > 0 {
			stats.withTCode++
		}
	}
	return stats
}

// countLabel accorde le libellé d'une métrique (singulier seulement pour 1).
func countLabel(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

// kbMetric rend une métrique texte nu : valeur mono tabular-nums et libellé
// lisible, sans pilule.
func kbMetric(value int, label string) gomponents.Node {
	return Div(Class("console-metric"),
		Span(Class("console-metric-value"), gomponents.Text(strconv.Itoa(value))),
		Span(Class("console-metric-label"), gomponents.Text(label)),
	)
}

// kbMetrics rend la synthèse de l'accueil en quatre métriques texte nu.
func kbMetrics(kbs []kb.KB) gomponents.Node {
	stats := countKBStats(kbs)
	return Div(Class("console-metrics"),
		kbMetric(stats.fiches, countLabel(stats.fiches, "Fiche", "Fiches")),
		kbMetric(stats.tags, countLabel(stats.tags, "Tag", "Tags")),
		kbMetric(stats.modulated, countLabel(stats.modulated, "Modulée", "Modulées")),
		kbMetric(stats.withTCode, "Avec T-code"),
	)
}

// PageAccueil affiche la page d'accueil : barre d'outils (titre, synthèse
// mono, actions), recherche command-palette + tri + bascule cartes/tableau,
// filtres de tags segmentés puis cartes des KB existantes (filtrées sur les
// tags fournis, AND à la Logseq : tous les tags requis).
func PageAccueil(currentPath string, kbs []kb.KB, filtreTags ...string) gomponents.Node {
	var cards []gomponents.Node
	for _, k := range kbs {
		cards = append(cards, kbCard(k))
	}
	// Normalisation défensive (production déjà normalisée par l'adapter) :
	// des valeurs vides/interdites doivent rester sémantiquement « sans filtre ».
	filtreTags = kb.NormalizeTagFilter(filtreTags)
	hasFiltre := len(filtreTags) > 0

	// Barre d'outils : titre + sous-titre + synthèse mono, actions à droite
	// (Dossier local remonté du pied de page + Nouvelle KB libre). Le CTA
	// primaire « Créer une KB » vit dans la navbar.
	header := []gomponents.Node{
		Div(Class("pb-5 border-b border-g-border"),
			Div(Class("flex items-start justify-between gap-4 flex-wrap"),
				Div(Class("min-w-0 space-y-2"),
					Div(Class("flex items-center gap-3"),
						Span(Class("kb-masthead-bar"), gomponents.Attr("aria-hidden", "true")),
						H1(Class("text-2xl sm:text-3xl font-semibold tracking-tight text-g-hi"),
							gomponents.Text("Bases de connaissances")),
					),
					P(Class("max-w-2xl text-sm text-g-text"),
						gomponents.Text("Fiches d'incidents SAP/ERP : symptômes, cause racine et résolution.")),
					kbMetrics(kbs),
				),
				Div(Class("flex items-center gap-2 flex-wrap"),
					PageLocalBar(),
					A(Href("/kb/new/quick"),
						Class("nord-btn-secondary"),
						Span(Class("leading-none"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("+")),
						gomponents.Text("Nouvelle KB libre"),
					),
				),
			),
		),
	}

	// Recherche fuzzy, tri, bascule et filtres segmentés : rendus seulement
	// s'il y a des cartes (les états vides n'ont rien à filtrer).
	hasKBs := len(kbs) > 0
	if hasKBs {
		header = append(header,
			Div(Class("flex flex-col sm:flex-row sm:items-center gap-3"),
				searchField("kb-search", "kb-search-count", "kb-no-results",
					"Rechercher un ID, message ou tag…",
					"Aucune KB correspondant à", true),
				A(Href("/kb/search"),
					Class("nord-btn-secondary shrink-0"),
					gomponents.Text("Recherche avancée"),
				),
				Div(Class("flex items-center gap-2 flex-wrap"),
					kbSortSelect(),
					viewToggleButtons(),
				),
			),
			tagSegmentRow(kbs, filtreTags),
		)
	}

	content := []gomponents.Node{
		Div(Class("max-w-6xl mx-auto px-6 py-8 space-y-5"), gomponents.Group(header)),
	}

	switch {
	case len(kbs) == 0 && hasFiltre:
		// Aucune KB pour ces tags : état vide dédié avec réinitialisation
		// du filtre ou création d'une nouvelle fiche.
		content = append(content,
			Div(Class("max-w-6xl mx-auto px-6 pb-8"),
				Div(Class("nord-surface p-10 text-center space-y-3"),
					P(Class("text-g-hi font-medium"),
						gomponents.Text("Aucune KB avec le(s) tag(s) « "+strings.Join(filtreTags, ", ")+" ».")),
					P(Class("text-sm text-g-text"),
						gomponents.Text("Aucune fiche ne correspond à ce filtre. Réinitialisez les filtres ou créez une KB.")),
					Div(Class("flex items-center justify-center gap-2 flex-wrap"),
						A(Href("/"), Class("nord-btn-secondary"), gomponents.Text("Réinitialiser les filtres")),
						A(Href("/kb/new"), Class("nord-btn-primary"), gomponents.Text("Créer une KB")),
					),
				),
			),
		)
	case len(kbs) == 0:
		content = append(content,
			// état vide togglé par grz-local : des articles locaux font
			// disparaître « Aucune KB enregistrée ».
			Div(ID("kb-empty"), Class("max-w-6xl mx-auto px-6 pb-8"),
				Div(Class("nord-surface p-10 text-center space-y-3"),
					P(Class("text-g-hi font-medium"), gomponents.Text("Aucune KB enregistrée.")),
					P(Class("text-sm text-g-text"),
						gomponents.Text("Déposez votre première fiche d'incident SAP/ERP pour capitaliser symptômes, cause et résolution.")),
					Div(Class("flex items-center justify-center gap-2 flex-wrap"),
						A(Href("/kb/new"), Class("nord-btn-primary"), gomponents.Text("Créer une KB")),
						A(Href("/kb/new/quick"), Class("nord-btn-secondary"), gomponents.Text("Nouvelle KB libre")),
					),
				),
			),
		)
	default:
		content = append(content,
			// Conteneurs distincts du moteur fuzzy (comptage par vue
			// visible), grille puis tableau. Le SCRIPT de bascule est
			// injecté plus bas, après la grille : exécuté au parsing, il
			// ne la verrait pas sinon.
			kbTable(kbs),
		)
	}

	// Grille des cartes : toujours rendue (même vide) — les articles
	// locaux de la bibliothèque FSA s'invitent à côté des KB partagées.
	// Un filtre actif suspend l'injection (les tags locaux ne sont pas
	// filtrables, le résultat resterait trompeur).
	content = append(content,
		Div(ID("kb-cards"),
			Class("max-w-6xl mx-auto px-6 pb-8 grid grid-cols-1 sm:grid-cols-2 lg:grid-cols-3 gap-5"),
			gomponents.Attr("data-fuzzy-view", "grid"),
			gomponents.If(hasFiltre, gomponents.Attr("data-tag-filtered", "1")),
			gomponents.Group(cards),
		),
	)

	// État « aucun résultat » togglé par le script, recherche fuzzy, tri et
	// bascule de vue — injectés APRÈS la grille, qu'ils doivent trouver
	// dans le DOM au moment de s'exécuter.
	if hasKBs {
		content = append(content,
			noResultsBlock("kb-no-results", "max-w-6xl mx-auto px-6 pb-8"),
			searchScriptNode(),
			sortScriptNode(),
			viewToggleScriptNode(),
		)
	}

	// Shell du tiroir AVANT le script local : le script grz-local s'exécute
	// au parsing et capture les éléments du tiroir — le shell doit exister
	// avant lui (les fiches locales s'y ouvrent). La barre « Dossier local »
	// est remontée dans l'en-tête ; son script reste ici, après le tiroir.
	content = append(content, drawerShell(), localKBScriptNode())

	return layout("Kally - Bases de connaissances", currentPath, content)
}

// kbCard est la carte d'une KB, canon « console » : en-tête mono non
// encadré `ID · Module SAP · date` (séparateur point médian, date en
// tabular-nums à droite), titre = 1re ligne de l'erreur (line-clamp-2),
// extrait = lignes suivantes (line-clamp-2), pied : tag principal mono
// cliquable et premier T-code dérivé (Frost 0). Surface g-widget liseré fin,
// le survol pousse le liseré vers l'accent.
// Technique "stretched link" : la carte est un <div> et un lien invisible
// (<a absolute inset-0>) couvre toute la carte — le clic entier est le
// seul moyen de navigation (pas d'affordance textuelle redondante).
func kbCard(k kb.KB) gomponents.Node {
	nodes := []gomponents.Node{
		Class("kb-card"),
		// Clé de recherche fuzzy (évaluée côté client, voir home_search.go)
		Data("search", searchText(k)),
		// Lien invisible couvrant toute la carte : navigation native
		// (sans JS) et déclencheur du tiroir (data-kb-drawer, câblé par
		// le script grz-drawer)
		A(
			Href("/kb/detail?id="+k.ID),
			Class("absolute inset-0 rounded-xl"),
			gomponents.Attr("data-kb-drawer", k.ID),
		),
		cardHeader(k),
		cardTitleAndExcerpt(k),
		cardFooter(k),
	}
	nodes = append(nodes, sortAttrs(k)...)
	return Div(nodes...)
}

// cardHeader : en-tête zéro-pilule `ID · SAP MM · date` — l'ID et le module
// regroupés à gauche (min-w-0), la date en tabular-nums à droite. Rien n'est
// inventé : pas de module, pas de date, pas d'affichage.
func cardHeader(k kb.KB) gomponents.Node {
	left := []gomponents.Node{
		Span(Class("font-mono text-xs font-semibold text-g-accent-text truncate"), gomponents.Text(k.ID)),
	}
	if module := moduleSAP(k.Tags); module != "" {
		left = append(left,
			Span(Class("text-g-text"), gomponents.Text("·")),
			Span(Class("text-xs text-g-text"), gomponents.Text(module)),
		)
	}

	row := []gomponents.Node{
		Div(Class("relative z-10 flex items-baseline gap-2 min-w-0 flex-wrap"),
			gomponents.Group(left),
		),
	}
	if !k.Modified.IsZero() {
		row = append(row,
			Span(Class("relative z-10 ml-auto shrink-0 tabular-nums font-mono text-[11px] text-g-text"),
				gomponents.Text(k.Modified.Format("2006-01-02"))),
		)
	}
	return Div(Class("flex items-baseline justify-between gap-2"), gomponents.Group(row))
}

// cardTitleAndExcerpt : titre = première ligne de l'erreur (semibold,
// line-clamp-2), repli italique sur la première ligne des notes ou « Sans
// titre renseigné » ; extrait = lignes suivantes (text-xs, line-clamp-2).
func cardTitleAndExcerpt(k kb.KB) gomponents.Node {
	nodes := []gomponents.Node{}
	titre, fallback := cardTitle(k)
	if fallback {
		nodes = append(nodes,
			P(Class("relative z-0 text-sm italic font-medium text-g-text line-clamp-2 mt-2"),
				gomponents.Text(titre)))
	} else {
		nodes = append(nodes,
			P(Class("relative z-0 text-sm font-semibold text-g-hi line-clamp-2 mt-2"),
				gomponents.Text(titre)))
	}
	if rest := cardExcerpt(k); rest != "" {
		nodes = append(nodes,
			P(Class("relative z-0 text-xs text-g-text line-clamp-2 mt-1"),
				gomponents.Text(rest)))
	}
	return gomponents.Group(nodes)
}

// cardFooter : tag principal (premier de la liste) en texte mono discret
// cliquable à gauche et premier T-code dérivé à droite (Frost 0). Le pied
// est poussé en bas de carte par .kb-card-footer (margin-top:auto).
func cardFooter(k kb.KB) gomponents.Node {
	items := []gomponents.Node{}
	if len(k.Tags) > 0 {
		items = append(items, cardTagChip(k.Tags[0]))
	}
	if codes := kBTcodes(k); len(codes) > 0 {
		items = append(items,
			Span(Class("ml-auto font-mono text-[11px] text-g-syn-type"), gomponents.Text(codes[0])),
		)
	}
	return Div(Class("kb-card-footer relative z-10 flex flex-wrap items-center justify-between gap-2"),
		gomponents.Group(items))
}

// kbSortSelect : sélecteur de tri des cartes et des lignes du tableau
// (script sortScript dans home_search.go).
func kbSortSelect() gomponents.Node {
	option := func(value, label string, selected bool) gomponents.Node {
		attrs := []gomponents.Node{Value(value)}
		if selected {
			attrs = append(attrs, gomponents.Attr("selected"))
		}
		attrs = append(attrs, gomponents.Text(label))
		return gomponents.El("option", attrs...)
	}
	return Div(Class("flex items-center"),
		Label(For("kb-sort"), Class("sr-only"), gomponents.Text("Trier par")),
		Select(
			ID("kb-sort"),
			Name("sort"),
			gomponents.Attr("aria-label", "Trier les fiches"),
			Class("nord-input nord-select text-xs"),
			option("recent", "Plus récentes", true),
			option("old", "Plus anciennes", false),
			option("id", "Identifiant", false),
			option("module", "Module", false),
			option("title", "Titre", false),
		),
	)
}

// viewToggleButtons : segmented control de deux boutons (icône + libellé
// court Cartes/Tableau) portant data-view-target, l'état réparti en
// aria-pressed (script viewToggle). Conteneur sur surface élevée, actif sur
// surface carte via .view-toggle-btn[aria-pressed="true"].
func viewToggleButtons() gomponents.Node {
	button := func(target, label, ariaLabel string, pressed bool, icon gomponents.Node) gomponents.Node {
		return Button(
			Type("button"),
			gomponents.Attr("data-view-target", target),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			gomponents.Attr("aria-label", ariaLabel),
			Class("view-toggle-btn inline-flex items-center gap-1.5 px-2.5 py-1.5 rounded-md text-xs text-g-text hover:text-g-hi transition-colors"),
			icon,
			Span(gomponents.Text(label)),
		)
	}
	pressedDefault := true
	return Div(Class("inline-flex items-center gap-0.5 rounded-lg border border-g-border bg-g-block p-0.5"),
		button("grid", "Cartes", "Vue cartes", pressedDefault, gridIconSVG()),
		button("table", "Tableau", "Vue tableau", !pressedDefault, tableIconSVG()),
	)
}

func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}

// gridIconSVG : icône grille (quatre carrés).
func gridIconSVG() gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "14"),
		gomponents.Attr("height", "14"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.El("path",
			gomponents.Attr("d", "M4 4h7v7H4zM13 4h7v7h-7zM4 13h7v7H4zM13 13h7v7h-7z"),
			gomponents.Attr("stroke", "currentColor"), gomponents.Attr("stroke-width", "1.5"),
			gomponents.Attr("stroke-linecap", "round"), gomponents.Attr("stroke-linejoin", "round"),
		),
	)
}

// tableIconSVG : icône tableau (tailles-lignes).
func tableIconSVG() gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "14"),
		gomponents.Attr("height", "14"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.El("path",
			gomponents.Attr("d", "M4 5h16M4 10h16M4 15h16M4 19h16"),
			gomponents.Attr("stroke", "currentColor"), gomponents.Attr("stroke-width", "1.5"),
			gomponents.Attr("stroke-linecap", "round"),
		),
	)
}

// cardTagChip : tag cliquable en texte nu (canon Nord, zéro chip).
func cardTagChip(tag string) gomponents.Node {
	return A(Href("/?tag="+url.QueryEscape(tag)),
		Class("font-mono text-[11px] text-g-text hover:text-g-hi transition-colors"),
		gomponents.Text(tag))
}

// afterFirstLine retourne les lignes suivant la première ligne non vide
// (l'extrait de carte : le titre est la première).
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

// tagCounts compte les KB portant chaque tag (liste reçue par la page).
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

// tagSegmentRow agrège tous les tags des KB rendues, les trie, et les rend
// en boutons segmentés cliquables : bouton « Toutes (N) » actif par défaut,
// un tag actif pointe vers l'URL SANS lui (retrait), un inactif vers l'URL
// avec lui (ajout), chaque tag portant son compteur. Un lien « Réinitialiser »
// apparaît dès qu'un filtre tag ou une recherche est actif.
func tagSegmentRow(kbs []kb.KB, filtreTags []string) gomponents.Node {
	tags := allTags(kbs)
	counts := tagCounts(kbs)
	hasFiltre := len(filtreTags) > 0

	segments := make([]gomponents.Node, 0, len(tags)+2)
	segments = append(segments, tagSegment("/", fmt.Sprintf("Toutes (%d)", len(kbs)), !hasFiltre))

	for _, tag := range tags {
		active := slices.Contains(filtreTags, tag)
		href := filtreURLAvec(filtreTags, tag)
		if active {
			href = filtreURLSans(filtreTags, tag)
		}
		segments = append(segments, tagSegment(href, fmt.Sprintf("%s (%d)", tag, counts[tag]), active))
	}

	resetClass := "hidden text-xs text-g-accent-text hover:underline"
	if hasFiltre {
		resetClass = "text-xs text-g-accent-text hover:underline"
	}
	segments = append(segments,
		A(Href("/"), Class(resetClass), gomponents.Attr("data-fuzzy-reset", "1"),
			gomponents.Text("Réinitialiser")),
	)

	return Div(Class("flex flex-wrap items-center gap-1.5"), gomponents.Group(segments))
}

// tagSegment est un bouton de filtre segmenté : bordure et texte accent,
// fond Frost translucide quand actif (.tag-chip[aria-pressed="true"]),
// aria-pressed porte l'état pour l'AT.
func tagSegment(href, label string, active bool) gomponents.Node {
	cls := "tag-chip px-2.5 py-1 rounded-md border font-mono text-[11px] whitespace-nowrap transition-colors"
	if active {
		cls += " text-g-accent-text border-g-accent"
	} else {
		cls += " text-g-text border-g-border hover:text-g-hi hover:border-g-cyan"
	}
	return A(Href(href), Class(cls), gomponents.Attr("aria-pressed", strconv.FormatBool(active)), gomponents.Text(label))
}

// allTags retourne les tags distincts des KB, triés (ordre stable).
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

// filtreURLSans construit l'URL du filtre sans le tag retiré : sans tag
// restant, retour à l'accueil non filtré.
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
