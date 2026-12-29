package pages

import (
	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// Bibliothèque locale (File System Access) : le comportement client vit
// dans assets/app.js (module ES) — le serveur ne fournit que des
// transformations sans état (/kb/local/serialize | parse | render) autour
// du codec unique internal/kbfile. Ces helpers rendent les points d'ancrage
// (data-local-block, data-local-connect, data-local-save) sur lesquels le
// script s'appuie. Sans File System Access (Firefox/Safari, origine non
// sécurisée), la barre reste masquée ou explique l'indisponibilité.

// localConnectIcon : icône dossier décorative.
func localConnectIcon() gomponents.Node {
	return svgIcon(14, "M3 7a1 1 0 0 1 1-1h5l2 2h8a1 1 0 0 1 1 1v9a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z")
}

// LocalSaveToggle retourne la bascule d'enregistrement local des
// formulaires de création : cachée par défaut, révélée par app.js quand
// File System Access est disponible.
func LocalSaveToggle() gomponents.Node {
	return Div(
		Data("local-block", "1"),
		Class("local-block"),
		gomponents.Attr("hidden"),
		Label(Class("check-row"),
			Input(Type("checkbox"), ID("kb-local-save")),
			Span(gomponents.Text("Enregistrer dans mon dossier local (ce poste uniquement)")),
		),
		Div(Class("local-actions"),
			Button(
				Type("button"),
				Class("btn btn-secondary btn-sm"),
				Data("local-connect", "1"),
				localConnectIcon(),
				Span(gomponents.Text("Connecter mon dossier")),
			),
			Span(Class("local-status"), Data("local-status", "1")),
		),
	)
}

// PageLocalBar retourne la barre « Dossier local » de la sidebar : bouton
// de connexion du dossier, état, révélée par app.js si FSA est disponible.
func PageLocalBar() gomponents.Node {
	return Div(
		ID("local-kb-bar"),
		Data("local-block", "1"),
		Data("local-bar", "1"),
		Class("local-bar"),
		gomponents.Attr("hidden"),
		Button(
			Type("button"),
			Class("nav-item local-connect"),
			Data("local-connect", "1"),
			localConnectIcon(),
			Span(Class("nav-label-text"), gomponents.Text("Dossier local")),
		),
		Span(ID("local-kb-status"), Class("local-status"), Data("local-status", "1")),
	)
}
