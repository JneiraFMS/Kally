package pages

import (
	"strings"

	"maragu.dev/gomponents"
	"maragu.dev/gomponents/components"
	. "maragu.dev/gomponents/html"
)

// themeInitScript : anti-FOUC — applique data-theme sur <html> AVANT le
// chargement des feuilles CSS (préférence mémorisée, sinon préférence
// système). Marqueur grz-theme-init.
const themeInitScript = `/* grz-theme-init */
(function () {
"use strict";
var t = null;
try { t = localStorage.getItem("grz-theme"); } catch (e) {}
if (t !== "light" && t !== "dark") {
	t = (window.matchMedia && window.matchMedia("(prefers-color-scheme: light)").matches) ? "light" : "dark";
}
document.documentElement.dataset.theme = t;
})();`

// activeNavKey retourne la clé de navigation active pour currentPath.
func activeNavKey(currentPath string) string {
	switch {
	case currentPath == "/kb/graph":
		return "graph"
	case currentPath == "/cheatsheet":
		return "cheat"
	case currentPath == "/aide":
		return "help"
	case currentPath == "/journal" || strings.HasPrefix(currentPath, "/journal/"):
		return "journal"
	default:
		return "kb"
	}
}

// navHrefFor : route principale associée à une clé de navigation.
func navHrefFor(key string) string {
	switch key {
	case "graph":
		return "/kb/graph"
	case "journal":
		return "/journal"
	case "cheat":
		return "/cheatsheet"
	case "help":
		return "/aide"
	default:
		return "/"
	}
}

// routeSubCrumb retourne le libellé du sous-écran (Nouvelle fiche, Modifier,
// Recherche…) ou "" si la route est une vue de premier niveau.
func routeSubCrumb(currentPath string) string {
	switch {
	case currentPath == "/kb/new" || currentPath == "/kb/new/quick":
		return "Nouvelle fiche"
	case currentPath == "/kb/edit":
		return "Modifier"
	case currentPath == "/kb/search":
		return "Recherche"
	case currentPath == "/kb/detail":
		return "Détail"
	case currentPath == "/journal/new":
		return "Nouvelle entrée"
	case currentPath == "/journal/search":
		return "Recherche"
	case strings.HasPrefix(currentPath, "/journal/") && strings.HasSuffix(currentPath, "/edit"):
		return "Modifier"
	default:
		return ""
	}
}

// breadcrumb construit le fil d'Ariane « Nodus / Vue / [Sous-écran] / [Tag] ».
func breadcrumb(currentPath string, extra []string) gomponents.Node {
	key := activeNavKey(currentPath)
	viewLabel := navLabel(key)
	items := []gomponents.Node{
		A(Href("/"), Class("crumb-link"), gomponents.Text("Nodus")),
	}
	addSep := func() {
		items = append(items, Span(Class("crumb-sep"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("/")))
	}
	addSep()
	sub := routeSubCrumb(currentPath)
	homeTag := len(extra) > 0 && key == "kb" && (currentPath == "/" || currentPath == "")
	switch {
	case sub != "":
		items = append(items, A(Href(navHrefFor(key)), Class("crumb-link"), gomponents.Text(viewLabel)))
		addSep()
		items = append(items, Span(Class("crumb-current"), gomponents.Attr("aria-current", "page"), gomponents.Text(sub)))
		if len(extra) > 0 {
			addSep()
			items = append(items, Span(Class("crumb-tag"), gomponents.Text(strings.Join(extra, " · "))))
		}
	case homeTag:
		items = append(items, A(Href("/"), Class("crumb-link"), gomponents.Text(viewLabel)))
		addSep()
		items = append(items, Span(Class("crumb-current"), gomponents.Attr("aria-current", "page"), gomponents.Text(strings.Join(extra, " · "))))
	default:
		items = append(items, Span(Class("crumb-current"), gomponents.Attr("aria-current", "page"), gomponents.Text(viewLabel)))
		if len(extra) > 0 {
			addSep()
			items = append(items, Span(Class("crumb-tag"), gomponents.Text(strings.Join(extra, " · "))))
		}
	}
	return Nav(Class("breadcrumb"), gomponents.Attr("aria-label", "Fil d'Ariane"), gomponents.Group(items))
}

func navLabel(key string) string {
	switch key {
	case "graph":
		return "Graphe"
	case "journal":
		return "Journal"
	case "cheat":
		return "Aide-mémoire SAP"
	case "help":
		return "Aide"
	default:
		return "Fiches KB"
	}
}

// sidebarNavItem rend un lien de navigation latérale avec compteur optionnel.
func sidebarNavItem(key, label, href, icon string, countAttr string, active bool) gomponents.Node {
	var count gomponents.Node
	if countAttr != "" {
		count = Span(Class("nav-count tabular"), Data("nav-count", countAttr), gomponents.Attr("aria-hidden", "true"))
	}
	attrs := []gomponents.Node{
		Href(href),
		Class("nav-item"),
	}
	if active {
		attrs = append(attrs, gomponents.Attr("aria-current", "page"))
	}
	var iconNode gomponents.Node
	switch icon {
	case "book":
		iconNode = iconBook(18)
	case "graph":
		iconNode = iconGraph(18)
	case "journal":
		iconNode = iconJournal(18)
	case "cheat":
		iconNode = iconCheat(18)
	case "help":
		iconNode = iconHelp(18)
	}
	attrs = append(attrs, iconNode, Span(Class("nav-label-text"), gomponents.Text(label)))
	if countAttr != "" {
		attrs = append(attrs, count)
	}
	return A(attrs...)
}

// sidebar assemble la barre latérale fixe (240 px desktop, tiroir mobile).
func sidebar(currentPath string) gomponents.Node {
	active := activeNavKey(currentPath)
	themeButton := Button(
		Type("button"),
		ID("theme-toggle"),
		Class("theme-toggle"),
		Data("theme-toggle", "1"),
		gomponents.Attr("aria-label", "Changer de thème"),
		Span(Class("theme-icon theme-icon-sun"), iconSun(18)),
		Span(Class("theme-icon theme-icon-moon"), iconMoon(18)),
		Span(Class("theme-toggle-text"),
			Span(Class("theme-toggle-name"), Data("theme-name", "1"), gomponents.Text("Snow Storm")),
			Span(Class("theme-toggle-mode"), Data("theme-mode", "1"), gomponents.Text("Clair")),
		),
	)

	return Aside(
		Class("sidebar"),
		ID("sidebar"),
		gomponents.Attr("aria-label", "Navigation principale"),
		Div(Class("sidebar-brand"),
			A(Href("/"),
				Class("brand-link"),
				gomponents.Attr("aria-label", "Nodus — Accueil"),
				logoNodus(),
				Span(Class("brand-name"), gomponents.Text("Nodus")),
			),
		),
		Button(
			Type("button"),
			Class("sidebar-search"),
			Data("open-palette", "1"),
			gomponents.Attr("aria-label", "Ouvrir la recherche et la palette de commandes"),
			iconSearch(16),
			Span(Class("sidebar-search-label"), gomponents.Text("Rechercher…")),
			gomponents.El("kbd", Class("kbd"), gomponents.Text("⌘K")),
		),
		Nav(Class("sidebar-nav"), gomponents.Attr("aria-label", "Navigation"),
			P(Class("nav-section-label"), gomponents.Text("Espace de travail")),
			Div(Class("nav-group"),
				sidebarNavItem("kb", "Fiches KB", "/", "book", "kb", active == "kb"),
				sidebarNavItem("graph", "Graphe", "/kb/graph", "graph", "", active == "graph"),
				sidebarNavItem("journal", "Journal", "/journal", "journal", "journal", active == "journal"),
				sidebarNavItem("cheat", "Aide-mémoire SAP", "/cheatsheet", "cheat", "", active == "cheat"),
				sidebarNavItem("help", "Aide", "/aide", "help", "", active == "help"),
			),
			P(Class("nav-section-label"), gomponents.Text("Tags")),
			Div(ID("sidebar-tags"), Class("sidebar-tags"),
				gomponents.Attr("data-sidebar-tags", "1"),
			),
		),
		Div(Class("sidebar-foot"),
			PageLocalBar(),
			themeButton,
		),
	)
}

// topbar : barre supérieure unique sticky (56px) — menu mobile, fil
// d'Ariane, recherche/thème sur mobile et UN SEUL bouton primaire
// « + Nouvelle fiche » (jamais dupliqué ailleurs).
func topbar(currentPath string, extraCrumbs []string) gomponents.Node {
	return Header(Class("topbar"),
		Button(
			Type("button"),
			ID("sidebar-toggle"),
			Class("icon-btn sidebar-toggle"),
			Data("sidebar-toggle", "1"),
			gomponents.Attr("aria-label", "Ouvrir la navigation"),
			gomponents.Attr("aria-controls", "sidebar"),
			gomponents.Attr("aria-expanded", "false"),
			iconMenu(18),
		),
		breadcrumb(currentPath, extraCrumbs),
		Div(Class("topbar-actions"),
			Button(
				Type("button"),
				Class("icon-btn topbar-icon"),
				Data("open-palette", "1"),
				gomponents.Attr("aria-label", "Rechercher"),
				iconSearch(18),
			),
			Button(
				Type("button"),
				Class("icon-btn topbar-icon theme-mobile"),
				Data("theme-toggle", "1"),
				gomponents.Attr("aria-label", "Changer de thème"),
				Span(Class("theme-icon theme-icon-sun"), iconSun(18)),
				Span(Class("theme-icon theme-icon-moon"), iconMoon(18)),
			),
			A(Href("/kb/new"),
				Class("btn btn-primary topbar-cta"),
				iconPlus(16),
				Span(gomponents.Text("Nouvelle fiche")),
			),
		),
	)
}

// commandPalette : modale centrée de la palette ⌘K (remplie et pilotée par
// app.js : résultats, clavier ↑/↓/Entrée/Échap).
func commandPalette() gomponents.Node {
	return Div(
		ID("palette-backdrop"),
		Class("palette-backdrop"),
		gomponents.Attr("hidden"),
		Data("palette-backdrop", "1"),
		Div(
			ID("command-palette"),
			Class("palette"),
			gomponents.Attr("role", "dialog"),
			gomponents.Attr("aria-modal", "true"),
			gomponents.Attr("aria-label", "Palette de commandes"),
			Div(Class("palette-search"),
				iconSearch(16),
				Input(
					ID("palette-input"),
					Type("search"),
					AutoComplete("off"),
					Placeholder("Rechercher une fiche ou une commande…"),
					gomponents.Attr("aria-label", "Rechercher une fiche ou une commande"),
					gomponents.Attr("aria-controls", "palette-results"),
					gomponents.Attr("aria-expanded", "true"),
					gomponents.Attr("role", "combobox"),
					gomponents.Attr("aria-autocomplete", "list"),
				),
				gomponents.El("kbd", Class("kbd"), gomponents.Text("Échap")),
			),
			Ul(ID("palette-results"), Class("palette-results"), gomponents.Attr("role", "listbox"), gomponents.Attr("aria-label", "Résultats")),
			P(Class("palette-hint"), gomponents.Text("↑ ↓ pour naviguer · Entrée pour ouvrir · Échap pour fermer")),
		),
	)
}

// toastRegion rend la région vide des toasts accessibles.
func toastRegion() gomponents.Node {
	return Div(
		ID("grz-toasts"),
		Class("toast-region"),
		gomponents.Attr("role", "status"),
		gomponents.Attr("aria-live", "polite"),
	)
}

// layout assemble la coquille applicative : sidebar (240 px desktop, tiroir
// mobile), topbar sticky (56 px), contenu principal, tiroir latéral KB,
// palette de commandes, toasts et module JS unique.
func layout(title string, currentPath string, content []gomponents.Node) gomponents.Node {
	return layoutWithCrumbs(title, currentPath, nil, content)
}

// layoutWithCrumbs : variante du layout acceptant des crumbes supplémentaires
// (ex. tag actif sur l'accueil).
func layoutWithCrumbs(title string, currentPath string, extraCrumbs []string, content []gomponents.Node) gomponents.Node {
	return components.HTML5(components.HTML5Props{
		Title:    title,
		Language: "fr",
		Head: []gomponents.Node{
			gomponents.El("script", gomponents.Raw(themeInitScript)),
			Link(Rel("stylesheet"), Href("/assets/tokens.css")),
			Link(Rel("stylesheet"), Href("/assets/layout.css")),
			Link(Rel("stylesheet"), Href("/assets/components.css")),
			Meta(Name("viewport"), Content("width=device-width, initial-scale=1")),
			Meta(Name("color-scheme"), Content("dark light")),
			Script(Type("module"), Src("/assets/app.js")),
		},
		Body: []gomponents.Node{
			A(Href("#main"), Class("skip-link"), gomponents.Text("Aller au contenu")),
			Div(Class("app-shell"),
				sidebar(currentPath),
				Div(ID("sidebar-overlay"), Class("sidebar-overlay"), Data("sidebar-overlay", "1")),
				Div(Class("app-main"),
					topbar(currentPath, extraCrumbs),
					Main(ID("main"), Class("main-content"), TabIndex("-1"), gomponents.Group(content)),
				),
			),
			drawerShell(),
			commandPalette(),
			toastRegion(),
		},
	})
}

// searchIconSVG : loupe décorative des champs de recherche.
func searchIconSVG() gomponents.Node {
	return gomponents.El("svg",
		Class("search-icon"),
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "16"),
		gomponents.Attr("height", "16"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "11"), gomponents.Attr("cy", "11"), gomponents.Attr("r", "7")),
		gomponents.El("path", gomponents.Attr("d", "M20 20l-3.5-3.5")),
	)
}

func boolToStr(b bool) string {
	if b {
		return "true"
	}
	return "false"
}
