package elements

import (
	"strings"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// NavbarElements est un item de la barre de navigation.
type NavbarElements struct {
	Label string
	Href  string
}

// NavbarPrimary est l'action principale de la navbar (CTA, zone droite).
// Zéro ⇔ pas de CTA rendu.
type NavbarPrimary struct {
	Label string
	Href  string
}

// logoSVG est la marque Nodus : un monogramme N tracé comme un réseau de
// nœuds (arêtes et nœuds en currentColor, couleur du lien qui l'enveloppe),
// traversé au centre par un losange accentué (g-accent, suit le thème).
// Signature immédiatement distincte de l'ancienne constellation à satellites.
func logoSVG() gomponents.Node {
	corner := func(cx, cy string) gomponents.Node {
		return gomponents.El("circle",
			gomponents.Attr("cx", cx), gomponents.Attr("cy", cy), gomponents.Attr("r", "2.1"),
			gomponents.Attr("fill", "currentColor"),
		)
	}
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "32"),
		gomponents.Attr("height", "32"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		// Le N du réseau : montant gauche, diagonale, montant droit.
		gomponents.El("path",
			gomponents.Attr("d", "M5.5 18.5V5.5L18.5 18.5V5.5"),
			gomponents.Attr("stroke", "currentColor"),
			gomponents.Attr("stroke-width", "1.8"),
			gomponents.Attr("stroke-linecap", "round"),
			gomponents.Attr("stroke-linejoin", "round"),
			gomponents.Attr("opacity", "0.55"),
		),
		corner("5.5", "5.5"),
		corner("5.5", "18.5"),
		corner("18.5", "5.5"),
		corner("18.5", "18.5"),
		// Nœud central en losange — couleur via la variable du thème
		// (presentation attributes SVG n'acceptent pas var() : style= est
		// le bon endroit)
		gomponents.El("path",
			gomponents.Attr("d", "M12 8.75L15.25 12L12 15.25L8.75 12Z"),
			gomponents.Attr("style", "fill: var(--g-accent)"),
		),
	)
}

// sunIcon / moonIcon : icônes de la bascule de thème (SVG vrai, pas de
// caractère Unicode). Le CSS du layout (theme-icon-sun / theme-icon-moon)
// n'affiche que celle du thème actif.
func sunIcon() gomponents.Node {
	return gomponents.El("svg",
		Class("theme-icon-sun"),
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "16"),
		gomponents.Attr("height", "16"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("circle", gomponents.Attr("cx", "12"), gomponents.Attr("cy", "12"), gomponents.Attr("r", "4")),
		gomponents.El("path", gomponents.Attr("d", "M12 2v2M12 20v2M4.93 4.93l1.41 1.41M17.66 17.66l1.41 1.41M2 12h2M20 12h2M4.93 19.07l1.41-1.41M17.66 6.34l1.41-1.41")),
	)
}

func moonIcon() gomponents.Node {
	return gomponents.El("svg",
		Class("theme-icon-moon"),
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "16"),
		gomponents.Attr("height", "16"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.Attr("stroke-linejoin", "round"),
		gomponents.El("path", gomponents.Attr("d", "M21 12.8A8.5 8.5 0 1 1 11.2 3a6.5 6.5 0 0 0 9.8 9.8Z")),
	)
}

// menuIcon : icône hamburger du menu mobile.
func menuIcon() gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "18"),
		gomponents.Attr("height", "18"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "1.8"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("path", gomponents.Attr("d", "M4 7h16M4 12h16M4 17h16")),
	)
}

// isNavActive indique si un item de navigation est actif pour currentPath :
// /journal couvre ses sous-routes, /kb/graph reste exact, / couvre l'accueil
// et les routes KB (détail, recherche, création, édition) sauf le graphe.
func isNavActive(href, currentPath string) bool {
	switch href {
	case "/":
		if currentPath == "/" {
			return true
		}
		for _, prefix := range []string{"/kb/detail", "/kb/search", "/kb/new", "/kb/edit"} {
			if currentPath == prefix || strings.HasPrefix(currentPath, prefix+"/") {
				return true
			}
		}
		return false
	case "/journal":
		return currentPath == "/journal" || strings.HasPrefix(currentPath, "/journal/")
	case "/kb/graph":
		return currentPath == "/kb/graph"
	default:
		return href == currentPath
	}
}

// navbarLinkClass : classe d'un lien de navigation. L'item actif porte un
// soulignement 2px Frost 1 (g-cyan = #88c0d0 en sombre).
func navbarLinkClass(active bool) string {
	if active {
		return "relative py-2 text-g-hi font-medium text-sm after:absolute after:inset-x-0 after:bottom-0 after:h-0.5 after:bg-g-cyan after:content-['']"
	}
	return "relative py-2 text-g-text hover:text-g-hi transition-colors text-sm font-medium"
}

// mobileNavScript : ouvre/ferme le panneau de navigation mobile sous md et
// tient à jour aria-expanded.
const mobileNavScript = `/* grz-nav-mobile */
(function () {
"use strict";
var btn = document.getElementById("nav-menu-toggle");
var menu = document.getElementById("nav-mobile-menu");
if (!btn || !menu) return;
function setOpen(open) {
	menu.classList.toggle("hidden", !open);
	btn.setAttribute("aria-expanded", open ? "true" : "false");
	btn.setAttribute("aria-label", open ? "Fermer le menu" : "Ouvrir le menu");
}
btn.addEventListener("click", function () {
	setOpen(menu.classList.contains("hidden"));
});
})();`

// NavbarCustom : barre de navigation à trois zones sur une seule ligne
// (h-16), adossée à un filet bas fin sur le canvas (bg-g-bg) :
//  1. marque    — constellation SVG liée à l'accueil + wordmark « Nodus » ;
//  2. navigation — liens textuels (text-sm font-medium), item actif
//     souligné d'un filet 2px thématisé (g-cyan) ; menu mobile sous md ;
//  3. actions    — bascule clair/sombre carrée bordée (SVG Soleil/Lune,
//     comportement scripté par le layout) et CTA primaire accent avec « + »
//     (NavbarPrimary zéro ⇔ pas de CTA).
func NavbarCustom(elementList []NavbarElements, currentPath string, primary NavbarPrimary) gomponents.Node {
	var navItems []gomponents.Node
	var mobileItems []gomponents.Node

	for _, item := range elementList {
		isActive := isNavActive(item.Href, currentPath)
		navItems = append(navItems, A(
			Href(item.Href),
			Class(navbarLinkClass(isActive)),
			gomponents.Text(item.Label),
		))
		mobileItems = append(mobileItems, A(
			Href(item.Href),
			Class("block py-2 "+navbarLinkClass(isActive)),
			gomponents.Text(item.Label),
		))
	}

	hasCTA := primary.Label != "" && primary.Href != ""

	// Zone 3 : bascule de thème (carré bordé, cible 36×36) + CTA primaire
	actions := []gomponents.Node{
		Button(
			Type("button"),
			ID("theme-toggle"),
			gomponents.Attr("aria-label", "Changer de thème"),
			Class("w-9 h-9 inline-flex items-center justify-center rounded-md border border-g-border bg-g-block text-g-text hover:text-g-hi hover:border-g-cyan transition-colors"),
			sunIcon(),
			moonIcon(),
		),
	}
	if hasCTA {
		actions = append(actions,
			A(Href(primary.Href),
				Class("hidden md:inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-g-ink bg-g-accent text-xs font-semibold transition-colors"),
				Span(Class("leading-none"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("+")),
				gomponents.Text(primary.Label),
			),
		)
	}

	// Bouton menu mobile (sous md)
	mobileToggle := Button(
		Type("button"),
		ID("nav-menu-toggle"),
		gomponents.Attr("aria-label", "Ouvrir le menu"),
		gomponents.Attr("aria-controls", "nav-mobile-menu"),
		gomponents.Attr("aria-expanded", "false"),
		Class("md:hidden w-9 h-9 inline-flex items-center justify-center rounded-md border border-g-border bg-g-block text-g-text hover:text-g-hi hover:border-g-cyan transition-colors"),
		menuIcon(),
	)

	var mobileList []gomponents.Node
	mobileList = append(mobileList, gomponents.Group(mobileItems))
	if hasCTA {
		mobileList = append(mobileList,
			A(Href(primary.Href),
				Class("mt-2 inline-flex items-center gap-1.5 px-4 py-2 rounded-lg text-g-ink bg-g-accent text-xs font-semibold transition-colors"),
				Span(Class("leading-none"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("+")),
				gomponents.Text(primary.Label),
			),
		)
	}

	return Nav(
		Class("w-full border-b border-g-border bg-g-bg"),
		Div(Class("max-w-[1600px] mx-auto px-6 h-16 flex items-center justify-between"),
			// Zone 1 : marque — constellation + wordmark, regroupés en un
			// seul bloc serré (gap-2.5), sans cellule de largeur fixe.
			A(Href("/"),
				Class("flex items-center gap-2.5 text-g-hi hover:opacity-80 transition-opacity"),
				gomponents.Attr("aria-label", "Accueil"),
				logoSVG(),
				Span(Class("block text-sm font-semibold leading-tight text-g-hi"),
					gomponents.Text("Nodus"),
				),
			),
			// Zone 2 : navigation textuelle (desktop)
			Ol(
				Class("hidden md:flex items-center gap-6 text-sm font-medium list-none"),
				gomponents.Group(navItems),
			),
			// Zone 3 : actions (thème + CTA desktop + menu mobile)
			Div(Class("flex items-center gap-2"), gomponents.Group(actions), mobileToggle),
		),
		// Panneau mobile : replié par défaut, ouvert par le script ci-dessous.
		Div(
			ID("nav-mobile-menu"),
			Class("hidden md:hidden border-t border-g-border bg-g-bg px-6 py-3"),
			gomponents.Group(mobileList),
		),
		gomponents.El("script", gomponents.Raw(mobileNavScript)),
	)
}
