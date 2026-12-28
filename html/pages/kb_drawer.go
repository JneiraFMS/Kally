package pages

import (
	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// drawerShell : structure fixe du tiroir latéral (slide-over), rendue
// fermée par l'accueil quand il y a des cartes. Le script grz-drawer
// fetch le fragment GET /kb/panel?id=… dans #kb-drawer-body, met à jour
// l'en-tête fixe (ID mono + module) et fournit la fermeture (overlay,
// bouton carré, Échap) plus la navigation interne entre fiches liées.
//
// Amélioration progressive : les ancres cartes/lignes gardent leur href
// natif /kb/detail?id=… — sans JavaScript, la navigation fonctionne.
//
// État fermé par CSS pur : le tiroir est hors écran (translateX(100%)) et
// l'overlay transparent + insensible aux pointeurs ; la classe .open
// inverse les deux. Aucun JS requis pour ne rien voir au premier rendu.
func drawerShell() gomponents.Node {
	return gomponents.Group([]gomponents.Node{
		drawerStyleNode(),
		// Overlay : ferme le tiroir au clic (comportement scripté)
		Div(
			ID("kb-drawer-overlay"),
			Class("kb-drawer-overlay fixed inset-0 z-40 bg-black/50"),
		),
		Aside(
			ID("kb-drawer"),
			gomponents.Attr("role", "dialog"),
			gomponents.Attr("aria-modal", "true"),
			gomponents.Attr("aria-label", "Détail de la KB"),
			Class("fixed inset-y-0 right-0 z-50 w-full max-w-2xl flex flex-col bg-g-widget border-l border-g-border"),
			// En-tête fixe : ID mono + module (mis à jour par le script
			// depuis data-kb-id / data-kb-module du fragment) + bouton
			// fermer carré 36×36.
			Div(Class("flex items-center justify-between gap-3 px-6 py-3 border-b border-g-border shrink-0"),
				Div(Class("flex items-baseline gap-2 min-w-0"),
					Span(ID("kb-drawer-id"), Class("font-mono text-sm font-semibold text-g-accent-text truncate")),
					Span(ID("kb-drawer-module"), Class("text-xs text-g-text truncate")),
				),
				Button(
					ID("kb-drawer-close"),
					Type("button"),
					gomponents.Attr("aria-label", "Fermer le détail"),
					Class("w-9 h-9 shrink-0 inline-flex items-center justify-center rounded-lg border border-g-border bg-g-block text-g-text hover:text-g-hi hover:border-g-cyan transition-colors"),
					closeIconSVG(),
				),
			),
			// Corps : le fragment y est injecté (innerHTML), défilement local
			Div(ID("kb-drawer-body"), Class("flex-1 overflow-y-auto")),
		),
		gomponents.El("script", gomponents.Raw(drawerScript)),
	})
}

// closeIconSVG : croix de fermeture du tiroir (SVG décoratif).
func closeIconSVG() gomponents.Node {
	return gomponents.El("svg",
		gomponents.Attr("viewBox", "0 0 24 24"),
		gomponents.Attr("width", "16"),
		gomponents.Attr("height", "16"),
		gomponents.Attr("aria-hidden", "true"),
		gomponents.Attr("fill", "none"),
		gomponents.Attr("stroke", "currentColor"),
		gomponents.Attr("stroke-width", "2"),
		gomponents.Attr("stroke-linecap", "round"),
		gomponents.El("path", gomponents.Attr("d", "M6 6l12 12M18 6L6 18")),
	)
}

// drawerCSS : transitions du tiroir — variables CSS du thème (rayons,
// easing, ombres portées), couleurs via tokens (pas de hex) ; la classe
// .open bascule position, opacité et pointer-events.
const drawerCSS = `
#kb-drawer { transition: transform 220ms var(--ease-settle); transform: translateX(100%); box-shadow: var(--shadow-drawer); pointer-events: none; }
#kb-drawer.open { transform: translateX(0); pointer-events: auto; }
#kb-drawer-overlay { transition: opacity 200ms var(--ease-settle); opacity: 0; pointer-events: none; }
#kb-drawer-overlay.open { opacity: 1; pointer-events: auto; }
`

// drawerStyleNode : le <style> du tiroir, consommant les tokens du thème.
func drawerStyleNode() gomponents.Node {
	return gomponents.El("style", gomponents.Raw(drawerCSS))
}

// drawerScript : le comportement du tiroir — ouverture via les ancres et
// lignes data-kb-drawer (fetch du fragment, repli natif sur href /
// data-kb-href si le réseau échoue), mise à jour de l'en-tête fixe depuis
// le fragment, navigation interne entre fiches liées, fermeture par
// overlay / bouton / Échap, restitution du focus.
const drawerScript = `/* grz-drawer */
(function () {
"use strict";
var drawer = document.getElementById("kb-drawer");
var body = document.getElementById("kb-drawer-body");
var overlay = document.getElementById("kb-drawer-overlay");
var closeBtn = document.getElementById("kb-drawer-close");
var idEl = document.getElementById("kb-drawer-id");
var moduleEl = document.getElementById("kb-drawer-module");
if (!drawer || !body || !overlay || !closeBtn) return;

var lastTrigger = null;

function openDrawer(trigger) {
	lastTrigger = trigger || null;
	body.scrollTop = 0;
	overlay.classList.add("open");
	drawer.classList.add("open");
	closeBtn.focus();
	// verrouille le défilement de la page derrière le tiroir
	document.body.style.overflow = "hidden";
}

function closeDrawer() {
	if (!drawer.classList.contains("open")) return;
	overlay.classList.remove("open");
	drawer.classList.remove("open");
	document.body.style.overflow = "";
	body.innerHTML = "";
	if (idEl) idEl.textContent = "";
	if (moduleEl) moduleEl.textContent = "";
	if (lastTrigger) lastTrigger.focus();
}

function loadPanel(id, trigger) {
	return fetch("/kb/panel?id=" + encodeURIComponent(id), { headers: { "Accept": "text/html" } })
		.then(function (res) {
			if (!res.ok) throw new Error("status " + res.status);
			return res.text();
		})
		.then(function (html) {
			body.innerHTML = html;
			var panel = body.querySelector("#kb-panel");
			if (idEl) idEl.textContent = (panel && panel.getAttribute("data-kb-id")) || id;
			if (moduleEl) moduleEl.textContent = (panel && panel.getAttribute("data-kb-module")) || "";
			openDrawer(trigger);
		});
}

// Ouverture : chaque déclencheur data-kb-drawer (ancre de carte ou ligne
// de tableau) fetch son fragment ; en cas d'échec (hors-ligne, serveur
// indisponible), la navigation native reste la porte de secours.
document.addEventListener("click", function (e) {
	var anchor = e.target.closest ? e.target.closest("[data-kb-drawer]") : null;
	if (anchor) {
		if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
		e.preventDefault();
		var id = anchor.getAttribute("data-kb-drawer");
		loadPanel(id, anchor).catch(function () {
			location.href = anchor.getAttribute("href") || anchor.getAttribute("data-kb-href") || ("/kb/detail?id=" + encodeURIComponent(id));
		});
		return;
	}
	// Navigation interne au tiroir : un lien de fiche liée recharge le
	// fragment dans le tiroir sans quitter la page.
	if (drawer.classList.contains("open") && e.target.closest && body.contains(e.target)) {
		var link = e.target.closest('a[href^="/kb/detail?id="]');
		if (!link) return;
		if (e.metaKey || e.ctrlKey || e.shiftKey || e.altKey || e.button !== 0) return;
		e.preventDefault();
		var href = link.getAttribute("href") || "";
		var nextID = decodeURIComponent(href.replace("/kb/detail?id=", ""));
		if (!nextID) return;
		loadPanel(nextID, lastTrigger);
	}
});

overlay.addEventListener("click", closeDrawer);
closeBtn.addEventListener("click", closeDrawer);
document.addEventListener("keydown", function (e) {
	if ("Escape" === e.key && drawer.classList.contains("open")) closeDrawer();
});
})();`
