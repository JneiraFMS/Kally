package elements

import (
	"strconv"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// Choix est une option d'un champ <select>.
type Choix struct {
	Valeur  string
	Libelle string
}

// ChampFormulaire décrit un champ d'un formulaire.
type ChampFormulaire struct {
	Nom          string  // Ex: "prenom" (pour le name="" du HTML)
	Type         string  // Ex: "text", "email", "textarea", "select"
	Label        string  // Ex: "Votre prénom :"
	Valeur       string  // Valeur pré-remplie (input) ou contenu (textarea)
	LectureSeule bool    // Champ non modifiable (ex: ID en modification)
	Mono         bool    // Police monospace (champs de traces / commandes)
	Rows         int     // Hauteur du textarea (0 → défaut 4 lignes)
	Images       bool    // Textarea acceptant le collage / dépôt d'images
	Placeholder  string  // Aide de saisie (placeholder)
	Choix        []Choix // Options d'un champ select (Type == "select")
}

// inputClass retourne la classe unique du contrôle : une seule valeur class
// est émise (deux attributs class seraient ignorés par le parseur HTML).
func inputClass(champ ChampFormulaire) string {
	cls := "input"
	if champ.Type == "textarea" {
		cls += " textarea"
	}
	if champ.Mono {
		cls += " input-mono"
	}
	if champ.LectureSeule {
		cls += " input-readonly"
	}
	if champ.Choix != nil && champ.Type == "select" {
		cls = "select"
	}
	return cls
}

// readOnlyAttr n'émet `readonly` que pour un champ verrouillé.
func readOnlyAttr(champ ChampFormulaire) gomponents.Node {
	return gomponents.If(champ.LectureSeule, gomponents.Attr("readonly"))
}

// fieldMessage : emplacement du message de validation sous le champ
// (rempli par app.js quand le champ porte .field-error).
func fieldMessage(nom string) gomponents.Node {
	return P(
		Class("field-message"),
		gomponents.Attr("data-field-message-for", "field-"+nom),
		gomponents.Attr("aria-live", "polite"),
	)
}

// InputCustom rend un champ de formulaire complet : libellé lié, contrôle
// (input, textarea ou select) et emplacement de message de validation.
func InputCustom(champ ChampFormulaire) gomponents.Node {
	if champ.Type == "hidden" {
		return Input(Type("hidden"), Name(champ.Nom), Value(champ.Valeur))
	}

	label := Label(
		For("field-"+champ.Nom),
		Class("field-label"),
		gomponents.Text(champ.Label),
	)

	if champ.Type == "select" {
		var options []gomponents.Node
		for _, choix := range champ.Choix {
			options = append(options, Option(
				Value(choix.Valeur),
				gomponents.If(choix.Valeur == champ.Valeur, gomponents.Attr("selected")),
				gomponents.Text(choix.Libelle),
			))
		}
		return Div(
			Class("field"),
			label,
			Select(
				Name(champ.Nom),
				ID("field-"+champ.Nom),
				Class(inputClass(champ)),
				gomponents.If(champ.LectureSeule, gomponents.Attr("disabled")),
				gomponents.Group(options),
			),
			fieldMessage(champ.Nom),
		)
	}

	if champ.Type == "textarea" {
		rows := champ.Rows
		if rows <= 0 {
			rows = 4
		}
		return Div(
			Class("field"),
			label,
			Textarea(
				Name(champ.Nom),
				ID("field-"+champ.Nom),
				gomponents.Attr("rows", strconv.Itoa(rows)),
				Class(inputClass(champ)),
				readOnlyAttr(champ),
				gomponents.If(champ.Placeholder != "", Placeholder(champ.Placeholder)),
				// Marqueur lu par le gestionnaire de collage d'images (app.js).
				gomponents.If(champ.Images, gomponents.Attr("data-image-paste")),
				gomponents.Text(champ.Valeur),
			),
			fieldMessage(champ.Nom),
		)
	}

	return Div(
		Class("field"),
		label,
		Input(
			Type(champ.Type),
			Name(champ.Nom),
			ID("field-"+champ.Nom),
			Value(champ.Valeur),
			Class(inputClass(champ)),
			readOnlyAttr(champ),
			gomponents.If(champ.Placeholder != "", Placeholder(champ.Placeholder)),
		),
		fieldMessage(champ.Nom),
	)
}

// formNode factorise la construction d'un formulaire POST natif (aucune
// dépendance JavaScript : il fonctionne sans script, app.js n'ajoute que
// des améliorations progressives).
func formNode(fields []ChampFormulaire, action string, bouton string, extra []gomponents.Node) gomponents.Node {
	var nodes []gomponents.Node
	for _, champ := range fields {
		nodes = append(nodes, InputCustom(champ))
	}
	nodes = append(nodes, extra...)
	nodes = append(nodes, Div(Class("form-actions"),
		Button(Type("submit"), Class("btn btn-primary"), gomponents.Text(bouton)),
	))

	return Form(
		Action(action),
		Method("post"),
		// Marqueur du script local FSA : ce formulaire sait enregistrer
		// dans la bibliothèque locale quand sa bascule est cochée.
		gomponents.If(len(extra) > 0, gomponents.Attr("data-local-save", "1")),
		Class("form-stack"),
		gomponents.Group(nodes),
	)
}

// FormCustomWithAction construit un formulaire POST natif vers action.
func FormCustomWithAction(fields []ChampFormulaire, action string, bouton string) gomponents.Node {
	return formNode(fields, action, bouton, nil)
}

// FormCustomWithActionExtra construit le même formulaire avec des nœuds
// supplémentaires rendus avant le bouton submit (ex. : bascule locale).
func FormCustomWithActionExtra(fields []ChampFormulaire, action string, bouton string, extra ...gomponents.Node) gomponents.Node {
	return formNode(fields, action, bouton, extra)
}
