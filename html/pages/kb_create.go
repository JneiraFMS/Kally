package pages

import (
	"strings"

	"grz/html/elements"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// kbEditorField associe un champ de formulaire à son mode d'affichage :
// « incident » (champs propres au mode Incident SAP), « note » (mode Note
// libre) ou « both » (toujours visible).
type kbEditorField struct {
	Champ elements.ChampFormulaire
	Scope string
}

// FormulaireKB transporte l'état d'un formulaire de KB rendu après une
// erreur : valeurs déjà saisies (clé = name du champ) et message à afficher
// dans la zone #reponse-serveur. Les champs en lecture seule ne sont jamais
// écrasés par Valeurs.
type FormulaireKB struct {
	Valeurs map[string]string
	Message gomponents.Node
}

// kbEditorDefaults : valeurs de départ d'une création (mode Incident).
func kbEditorDefaults() map[string]string {
	return map[string]string{"mode": "incident"}
}

// kbEditorFieldsFor décrit les champs de l'éditeur unifié, dans l'ordre de
// lecture : identité (ID, Module, T-codes), contenu (Erreur ou Titre, Tags,
// Lien externe, Notes, Résolution).
func kbEditorFieldsFor(valeurs map[string]string, edit bool, mode string) []kbEditorField {
	get := func(name string) string { return valeurs[name] }
	idChamp := elements.ChampFormulaire{
		Nom: "id", Type: "text", Label: "Identifiant (unique)", Valeur: get("id"),
		Mono: true, Placeholder: "ex. KB0103272", LectureSeule: edit,
	}
	if edit {
		idChamp.Label = "Identifiant"
	}
	return []kbEditorField{
		{Champ: idChamp, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "module", Type: "text", Label: "Module", Valeur: get("module"), Placeholder: "ex. Achats, Materials Management, MM"}, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "tcodes", Type: "text", Label: "T-codes (séparés par virgule)", Valeur: get("tcodes"), Mono: true, Placeholder: "ex. ME21N, ME22N"}, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "erreur", Type: "textarea", Label: "Message d'erreur (trace brute)", Valeur: get("erreur"), Mono: true, Rows: 4, Placeholder: "Message d'erreur ou symptôme observé"}, Scope: "incident"},
		{Champ: elements.ChampFormulaire{Nom: "titre", Type: "text", Label: "Titre", Valeur: get("titre"), Placeholder: "Titre de la note libre"}, Scope: "note"},
		{Champ: elements.ChampFormulaire{Nom: "tags", Type: "text", Label: "Tags (séparés par espace ou virgule)", Valeur: get("tags"), Placeholder: "ex. cc_flow, mm"}, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "link", Type: "url", Label: "Lien externe (optionnel)", Valeur: get("link"), Placeholder: "https://…"}, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "notes", Type: "textarea", Label: "Notes & diagnostic (Markdown, liens [[ID]] acceptés)", Valeur: get("notes"), Rows: 9, Images: true, Placeholder: "Cause racine, analyse, liens [[KB…]]"}, Scope: "both"},
		{Champ: elements.ChampFormulaire{Nom: "resolution", Type: "textarea", Label: "Résolution & modèle de réponse (Markdown)", Valeur: get("resolution"), Rows: 9, Images: true, Placeholder: "Solution et modèle de réponse à copier"}, Scope: "incident"},
	}
}

// PageKBCreate affiche l'éditeur unifié en mode Incident SAP.
func PageKBCreate(currentPath string) gomponents.Node {
	return PageKBCreateWith(currentPath, FormulaireKB{})
}

// PageKBCreateWith affiche l'éditeur de création en conservant les valeurs
// saisies et le message de validation (flux sans JavaScript).
func PageKBCreateWith(currentPath string, form FormulaireKB) gomponents.Node {
	return editorPage(currentPath, "Nouvelle fiche", "/kb", "Enregistrer la fiche", form, false, "incident")
}

// PageKBCreateQuick affiche l'éditeur unifié en mode Note libre.
func PageKBCreateQuick(currentPath string) gomponents.Node {
	return PageKBCreateQuickWith(currentPath, FormulaireKB{})
}

// PageKBCreateQuickWith ré-affiche l'éditeur unifié (mode Note libre) en
// conservant les valeurs saisies et le message de validation.
func PageKBCreateQuickWith(currentPath string, form FormulaireKB) gomponents.Node {
	return editorPage(currentPath, "Nouvelle note libre", "/kb/quick", "Enregistrer la note", form, false, "note")
}

// withValues retourne une copie des champs où les valeurs fournies
// remplacent celles d'origine (hors champs en lecture seule).
func withValues(base []elements.ChampFormulaire, valeurs map[string]string) []elements.ChampFormulaire {
	champs := make([]elements.ChampFormulaire, len(base))
	copy(champs, base)
	for i := range champs {
		if champs[i].LectureSeule {
			continue
		}
		if valeur, ok := valeurs[champs[i].Nom]; ok {
			champs[i].Valeur = valeur
		}
	}
	return champs
}

// editorModeFor détermine le mode initial : valeur explicite du formulaire,
// sinon mode par défaut.
func editorModeFor(form FormulaireKB, fallback string) string {
	if mode := form.Valeurs["mode"]; mode == "note" || mode == "incident" {
		return mode
	}
	return fallback
}

// editorMessage rend la zone de réponse serveur (message de validation ou
// de succès local).
func editorMessage(message gomponents.Node) gomponents.Node {
	var content []gomponents.Node
	if message != nil {
		content = append(content, message)
	}
	return Div(ID("reponse-serveur"), Class("form-response"), Role("status"), gomponents.Attr("aria-live", "polite"), gomponents.Group(content))
}

// editorPage assemble l'éditeur unifié : bascule segmentée Incident SAP |
// Note libre, onglets Édition | Aperçu, formulaire POST natif et panneau
// d'aperçu (rendu Markdown serveur via /kb/local/render).
func editorPage(currentPath, titre, action, submitLabel string, form FormulaireKB, edit bool, fallbackMode string) gomponents.Node {
	mode := editorModeFor(form, fallbackMode)
	if form.Valeurs == nil {
		form.Valeurs = map[string]string{}
	}
	values := map[string]string{}
	for k, v := range form.Valeurs {
		values[k] = v
	}
	// Valeurs dérivées pour les fiches existantes non encore saisies.
	if edit && values["id"] == "" {
		values["id"] = form.Valeurs["id"]
	}

	fields := kbEditorFieldsFor(values, edit, mode)
	var fieldNodes []gomponents.Node
	for _, f := range fields {
		hidden := (f.Scope == "incident" && mode == "note") || (f.Scope == "note" && mode == "incident")
		wrapperAttrs := []gomponents.Node{
			Class("editor-field"),
			Data("mode-field", f.Scope),
		}
		if hidden {
			wrapperAttrs = append(wrapperAttrs, gomponents.Attr("hidden"))
		}
		fieldNodes = append(fieldNodes, Div(append(wrapperAttrs, elements.InputCustom(f.Champ))...))
	}

	modeButton := func(value, label string, pressed bool) gomponents.Node {
		return Button(
			Type("button"),
			Class("seg-btn"),
			Data("editor-mode", value),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			gomponents.Text(label),
		)
	}

	formAttrs := []gomponents.Node{
		Action(action),
		Method("post"),
		Class("form-stack editor-form"),
		Data("editor-form", "1"),
		Data("mode", mode),
		Input(Type("hidden"), Name("mode"), Value(mode), Data("editor-mode-input", "1")),
		gomponents.Group(fieldNodes),
	}
	if !edit {
		formAttrs = append(formAttrs, Data("local-save", "1"), LocalSaveToggle())
	}
	formAttrs = append(formAttrs,
		Div(Class("form-actions"),
			Button(Type("submit"), Class("btn btn-primary"), gomponents.Text(submitLabel)),
			A(Href("/"), Class("btn btn-secondary"), gomponents.Text("Annuler")),
		),
	)
	formNode := Form(formAttrs...)

	return layout(titre, currentPath, []gomponents.Node{
		Div(Class("editor-page"),
			Div(Class("page-head"),
				Div(Class("page-head-text"),
					H1(gomponents.Text(titre)),
					P(Class("page-sub"), gomponents.Text("Incident SAP complet ou note libre : les deux modes partagent le même formulaire.")),
				),
				A(Href("/"), Class("btn btn-ghost btn-sm"), gomponents.Text("‹ Retour aux fiches")),
			),
			Div(Class("editor-shell"),
				Div(Class("editor-toolbar"),
					Div(Class("seg"), Role("group"), gomponents.Attr("aria-label", "Type de fiche"),
						modeButton("incident", "Incident SAP", mode == "incident"),
						modeButton("note", "Note libre", mode == "note"),
					),
					formTabs(),
				),
				Div(ID("form-edit-pane"), Data("preview-pane", "edit"),
					formNode,
					editorMessage(form.Message),
				),
				formPreviewPane(fields),
				editorHelpHint(),
			),
		),
	})
}

// editorHelpHint : rappel discret des raccourcis Markdown utiles.
func editorHelpHint() gomponents.Node {
	return P(Class("editor-hint"), gomponents.Text("Markdown accepté dans Notes et Résolution · liens wiki [[ID]] cliquables · collez ou déposez des images dans les zones Markdown."))
}

// formTabs rend la bascule segmentée Édition / Aperçu (vrais onglets
// interactifs, data-preview-target lu par editor.js).
func formTabs() gomponents.Node {
	tab := func(target, label string, pressed bool) gomponents.Node {
		return Button(
			Type("button"),
			Class("seg-btn"),
			Data("preview-target", target),
			gomponents.Attr("aria-pressed", boolToStr(pressed)),
			gomponents.Attr("role", "tab"),
			gomponents.Text(label),
		)
	}
	return Div(Class("seg form-tabs"),
		Role("tablist"),
		gomponents.Attr("aria-label", "Mode d'édition"),
		tab("edit", "Édition", true),
		tab("preview", "Aperçu", false),
	)
}

// formPreviewPane rend le panneau d'aperçu de l'éditeur : trace Erreur en
// mono (jamais du Markdown), titre, sections Notes / Résolution rendues par
// le serveur (POST /kb/local/render).
func formPreviewPane(fields []kbEditorField) gomponents.Node {
	has := func(nom string) bool {
		for _, f := range fields {
			if f.Champ.Nom == nom {
				return true
			}
		}
		return false
	}
	hasErreur := has("erreur")
	hasNotes := has("notes") || has("content")
	hasResolution := has("resolution")

	nodes := []gomponents.Node{
		ID("form-preview-pane"),
		Class("form-preview-pane"),
		Data("preview-pane", "preview"),
		gomponents.Attr("aria-live", "polite"),
		gomponents.Attr("hidden"),
	}
	if has("titre") {
		nodes = append(nodes, H2(ID("preview-titre"), Class("preview-title")))
	}
	if hasErreur {
		nodes = append(nodes, Div(Class("preview-section"),
			H2(Class("preview-section-title"), gomponents.Text("Erreur / Symptôme")),
			Pre(ID("preview-erreur"), Class("kb-error-box mono")),
		))
	}
	if hasNotes {
		titre := "Notes & diagnostic"
		if has("content") && !has("notes") {
			titre = "Note"
		}
		nodes = append(nodes, Div(Class("preview-section"),
			H2(Class("preview-section-title"), gomponents.Text(titre)),
			Div(ID("preview-notes"), Class("md preview-section")),
		))
	}
	if hasResolution {
		nodes = append(nodes, Div(Class("preview-section"),
			H2(Class("preview-section-title"), gomponents.Text("Résolution")),
			Div(ID("preview-resolution"), Class("md preview-section")),
		))
	}
	if !hasErreur && !hasNotes && !hasResolution {
		nodes = append(nodes, P(Class("preview-empty"), gomponents.Text("Rien à prévisualiser.")))
	}
	return Div(nodes...)
}

// PageKBCreateMarkdownHint est conservé comme point d'ancrage documentaire.
func PageKBCreateMarkdownHint() string {
	return "Les champs Notes et Résolution acceptent le Markdown."
}

// normalizeEditorValues complète les valeurs manquantes d'une fiche éditée.
func normalizeEditorValues(kvaleurs map[string]string) map[string]string {
	if kvaleurs["tags"] != "" {
		kvaleurs["tags"] = strings.Join(strings.Fields(strings.ReplaceAll(kvaleurs["tags"], ",", " ")), ", ")
	}
	return kvaleurs
}
