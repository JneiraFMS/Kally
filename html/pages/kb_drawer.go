package pages

import (
	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// drawerShell : structure fixe du tiroir latéral (slide-over) injecté dans
// le layout global. Fermé par défaut (CSS + aria-hidden), ouvert par kb.js
// qui charge le fragment GET /kb/panel?id=… dans #kb-drawer-body.
// Fonctionne sur mobile et en vues Grille/Tableau desktop ; les items
// gardent leur href natif /kb/detail?id=… (amélioration progressive).
func drawerShell() gomponents.Node {
	return gomponents.Group([]gomponents.Node{
		Div(
			ID("kb-drawer-overlay"),
			Class("drawer-overlay"),
			Data("drawer-overlay", "1"),
			gomponents.Attr("aria-hidden", "true"),
		),
		Aside(
			ID("kb-drawer"),
			Class("kb-drawer"),
			gomponents.Attr("role", "dialog"),
			gomponents.Attr("aria-modal", "true"),
			gomponents.Attr("aria-label", "Détail de la KB"),
			gomponents.Attr("aria-hidden", "true"),
			Div(Class("kb-drawer-head"),
				Div(Class("kb-drawer-heading"),
					Span(ID("kb-drawer-id"), Class("kb-drawer-id mono")),
					Span(ID("kb-drawer-module"), Class("kb-drawer-module")),
				),
				Button(
					ID("kb-drawer-close"),
					Type("button"),
					Class("icon-btn"),
					gomponents.Attr("aria-label", "Fermer le détail"),
					iconClose(18),
				),
			),
			Div(ID("kb-drawer-body"), Class("kb-drawer-body")),
		),
	})
}
