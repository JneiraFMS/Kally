package pages

import (
	"strconv"

	"grz/html/elements"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// journalFormFields décrit le formulaire de création d'une entrée de
// journal : une date et du markdown libre.
var journalFormFields = []elements.ChampFormulaire{
	{Nom: "date", Type: "date", Label: "Date du journal :"},
	{Nom: "content", Type: "textarea", Label: "Note (Markdown) :", Rows: 14, Images: true},
}

// FormulaireJournal transporte l'état d'un formulaire de journal rendu
// après une erreur : valeurs déjà saisies et message à afficher.
type FormulaireJournal struct {
	Valeurs map[string]string
	Message gomponents.Node
}

// PageJournalCreateWith affiche le formulaire d'entrée du journal.
func PageJournalCreateWith(currentPath string, form FormulaireJournal) gomponents.Node {
	champs := withJournalValues(journalFormFields, form.Valeurs)
	return formPage(currentPath, "Nouvelle entrée du journal", "/journal", champs, form.Message)
}

// PageJournalEdit affiche le formulaire d'édition d'un jour : legacy pour
// une note simple, multi-entrées structuré dès que le jour porte des
// métadonnées.
func PageJournalEdit(currentPath string, day domainjournal.Day, knownIDs ...string) gomponents.Node {
	if day.Legacy() {
		return PageJournalEditWith(currentPath, day.Date,
			FormulaireJournal{Valeurs: map[string]string{"content": day.Items[0].Content}}, knownIDs...)
	}
	valeurs := make(map[string]string, len(day.Items)*4)
	for i, item := range day.Items {
		prefix := journalItemFieldPrefix(i)
		valeurs[prefix+"time"] = item.Time
		valeurs[prefix+"kind"] = string(item.Kind)
		valeurs[prefix+"kb"] = item.KBLink
		valeurs[prefix+"content"] = item.Content
	}
	return PageJournalEditStructuredWith(currentPath, day.Date, len(day.Items),
		FormulaireJournal{Valeurs: valeurs}, knownIDs...)
}

// PageJournalEditWith ré-affiche le formulaire d'édition legacy en
// conservant les valeurs saisies et le message de validation.
func PageJournalEditWith(currentPath string, date string, form FormulaireJournal, knownIDs ...string) gomponents.Node {
	_ = knownIDs
	champs := append([]elements.ChampFormulaire(nil), journalFormFields...)
	champs[0].Valeur = date
	champs[0].LectureSeule = true
	champs = withJournalValues(champs, form.Valeurs)
	return formPage(currentPath, "Journal du "+formatDateFR(date), "/journal/edit", champs, form.Message)
}

// PageJournalEditStructuredWith ré-affiche le formulaire multi-entrées avec
// les valeurs saisies (préfixées item_<i>_) et son message de validation.
func PageJournalEditStructuredWith(currentPath, date string, count int, form FormulaireJournal, knownIDs ...string) gomponents.Node {
	champs := structuredEditFields(date, count, form.Valeurs, knownIDs)
	return formPage(currentPath, "Journal du "+formatDateFR(date), "/journal/edit", champs, form.Message)
}

func journalItemFieldPrefix(index int) string {
	return "item_" + strconv.Itoa(index) + "_"
}

func journalKindChoices() []elements.Choix {
	return []elements.Choix{
		{Valeur: string(domainjournal.KindNote), Libelle: "Note"},
		{Valeur: string(domainjournal.KindResolved), Libelle: "Résolu"},
		{Valeur: string(domainjournal.KindTodo), Libelle: "À suivre"},
	}
}

// journalKBChoices rend les options du sélecteur de KB liée.
func journalKBChoices(knownIDs []string, selected string) []elements.Choix {
	choices := []elements.Choix{{Valeur: "", Libelle: "Aucune KB liée"}}
	seen := map[string]bool{"": true}
	for _, id := range knownIDs {
		if seen[id] {
			continue
		}
		seen[id] = true
		choices = append(choices, elements.Choix{Valeur: id, Libelle: id})
	}
	if selected != "" && !seen[selected] {
		choices = append(choices, elements.Choix{Valeur: selected, Libelle: selected})
	}
	return choices
}

// structuredEditFields construit les champs du formulaire d'édition
// multi-entrées : date figée, marqueurs structurés puis un bloc
// heure/type/KB liée/contenu par entrée.
func structuredEditFields(date string, count int, valeurs map[string]string, knownIDs []string) []elements.ChampFormulaire {
	champs := []elements.ChampFormulaire{
		{Nom: "date", Type: "text", Label: "Date du journal :", Valeur: date, LectureSeule: true},
		{Nom: "structured", Type: "hidden", Valeur: "1"},
		{Nom: "item_count", Type: "hidden", Valeur: strconv.Itoa(count)},
	}
	for i := 0; i < count; i++ {
		prefix := journalItemFieldPrefix(i)
		kind := valeurs[prefix+"kind"]
		if kind == "" {
			kind = string(domainjournal.KindNote)
		}
		kb := valeurs[prefix+"kb"]
		champs = append(champs,
			elements.ChampFormulaire{
				Nom: prefix + "time", Type: "text", Label: "Heure (HH:MM) :",
				Valeur: valeurs[prefix+"time"], Mono: true,
			},
			elements.ChampFormulaire{
				Nom: prefix + "kind", Type: "select", Label: "Type :",
				Valeur: kind, Choix: journalKindChoices(),
			},
			elements.ChampFormulaire{
				Nom: prefix + "kb", Type: "select", Label: "KB liée :",
				Valeur: kb, Choix: journalKBChoices(knownIDs, kb),
			},
			elements.ChampFormulaire{
				Nom: prefix + "content", Type: "textarea", Label: "Contenu (Markdown) :",
				Valeur: valeurs[prefix+"content"], Rows: 6, Images: true,
			},
		)
	}
	return champs
}

// withJournalValues retourne une copie des champs où les valeurs fournies
// remplacent celles d'origine (hors champs en lecture seule).
func withJournalValues(base []elements.ChampFormulaire, valeurs map[string]string) []elements.ChampFormulaire {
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

// formPage assemble une page de formulaire (journal création/édition) :
// titre, onglets Édition | Aperçu, formulaire POST natif et zone de réponse.
func formPage(currentPath, titre, action string, champs []elements.ChampFormulaire, message gomponents.Node, extra ...gomponents.Node) gomponents.Node {
	fields := make([]kbEditorField, 0, len(champs))
	for _, c := range champs {
		fields = append(fields, kbEditorField{Champ: c, Scope: "both"})
	}
	var reponse []gomponents.Node
	if message != nil {
		reponse = append(reponse, message)
	}
	return layout(titre, currentPath, []gomponents.Node{
		Div(Class("editor-page"),
			Div(Class("page-head"),
				Div(Class("page-head-text"), H1(gomponents.Text(titre))),
				A(Href("/journal"), Class("btn btn-ghost btn-sm"), gomponents.Text("‹ Retour au journal")),
			),
			Div(Class("editor-shell"),
				Div(Class("editor-toolbar"), formTabs()),
				Div(ID("form-edit-pane"), Data("preview-pane", "edit"),
					elements.FormCustomWithActionExtra(champs, action, "Enregistrer", extra...),
					Div(ID("reponse-serveur"), Class("form-response"), Role("status"), gomponents.Attr("aria-live", "polite"), gomponents.Group(reponse)),
				),
				formPreviewPane(fields),
			),
		),
	})
}
