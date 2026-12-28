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
	Choix        []Choix // Options d'un champ select (Type == "select")
}

// inputBaseClass : composant Nord `.nord-input` (surface carte, bordure,
// focus cyan), placeholder assez contrasté (g-text, jamais g-muted).
const inputBaseClass = "nord-input mt-1 block w-full text-sm placeholder-g-text"

// inputEditableClass : fond des champs modifiables (porté par `.nord-input`).
const inputEditableClass = ""

// inputReadOnlyClass : un champ verrouillé reste reconnaissable (surface
// élevée g-block, texte courant, curseur interdit) sans désactiver la
// sélection du texte.
const inputReadOnlyClass = "bg-g-block text-g-text cursor-not-allowed"

// inputClass retourne la classe du champ : elle est concaténée en UNE seule
// valeur car deux attributs class sur la même balise sont ignorés par le
// parseur HTML (le style lecture seule disparaîtrait).
func inputClass(champ ChampFormulaire) string {
	cls := inputBaseClass
	if champ.LectureSeule {
		cls += " " + inputReadOnlyClass
	} else if inputEditableClass != "" {
		cls += " " + inputEditableClass
	}
	if champ.Mono {
		cls += " font-mono"
	}
	return cls
}

// readOnlyAttr n'émet `readonly` que pour un champ verrouillé.
func readOnlyAttr(champ ChampFormulaire) gomponents.Node {
	return gomponents.If(champ.LectureSeule, gomponents.Attr("readonly"))
}

// fieldMessage : emplacement du message de validation sous le champ
// (rempli par uiActionsScript depuis #reponse-serveur quand le champ porte
// .field-error, effacé dès la première saisie). Vide par défaut : la règle
// .field-message:empty le masque.
func fieldMessage(nom string) gomponents.Node {
	return P(
		Class("field-message"),
		gomponents.Attr("data-field-message-for", "field-"+nom),
		gomponents.Attr("aria-live", "polite"),
	)
}

func InputCustom(champ ChampFormulaire) gomponents.Node {
	if champ.Type == "hidden" {
		return Input(Type("hidden"), Name(champ.Nom), Value(champ.Valeur))
	}

	label := Label(
		For("field-"+champ.Nom),
		Class("block text-g-text text-xs font-medium"),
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
			Class("space-y-1"),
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
			Class("space-y-1"),
			label,
			Textarea(
				Name(champ.Nom),
				ID("field-"+champ.Nom),
				gomponents.Attr("rows", strconv.Itoa(rows)),
				Class(inputClass(champ)),
				readOnlyAttr(champ),
				// Marqueur lu par le script de collage (html/pages/image_paste.go).
				gomponents.If(champ.Images, gomponents.Attr("data-image-paste")),
				gomponents.Text(champ.Valeur),
			),
			fieldMessage(champ.Nom),
		)
	}

	return Div(
		Class("space-y-1"),
		label,
		Input(
			Type(champ.Type),
			Name(champ.Nom),
			ID("field-"+champ.Nom),
			Value(champ.Valeur),
			Class(inputClass(champ)),
			readOnlyAttr(champ),
		),
		fieldMessage(champ.Nom),
	)
}

// formNode factorise la construction du formulaire HTMX. Les nœuds extra
// (variadiques) sont rendus avant le bouton submit, dans le formulaire :
// bascules d'enregistrement partagées entre KB serves et bibliothèque
// locale.
func formNode(fields []ChampFormulaire, action string, bouton string, extra []gomponents.Node) gomponents.Node {
	var elements []gomponents.Node

	for _, champ := range fields {
		elements = append(elements, InputCustom(champ))
	}

	elements = append(elements, extra...)
	elements = append(elements, BoutonSubmit(bouton))

	return Form(
		// Fallback natif : sans JavaScript, le POST part quand même vers
		// action (htmx l'intercepte sinon).
		Action(action),
		Method("post"),
		// Attributs HTMX
		gomponents.Attr("hx-post", action),
		gomponents.Attr("hx-target", "#reponse-serveur"),
		// Anti double-submit : htmx désactive le bouton pendant l'échange.
		gomponents.Attr("hx-disabled-elt", "find button"),
		// Marqueur du script grz-local : ce formulaire sait enregistrer
		// dans la bibliothèque locale quand sa bascule est cochée.
		gomponents.If(len(extra) > 0, gomponents.Attr("data-local-save", "1")),
		Class("space-y-4"),

		gomponents.Group(elements),
	)
}

// FormCustomWithAction construit un formulaire HTMX pointant vers action.
func FormCustomWithAction(fields []ChampFormulaire, action string, bouton string) gomponents.Node {
	return formNode(fields, action, bouton, nil)
}

// FormCustomWithActionExtra construit le même formulaire avec des nœuds
// supplémentaires rendus avant le bouton submit (ex. : bascule
// « enregistrer dans mon dossier local »).
func FormCustomWithActionExtra(fields []ChampFormulaire, action string, bouton string, extra ...gomponents.Node) gomponents.Node {
	return formNode(fields, action, bouton, extra)
}
