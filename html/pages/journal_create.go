package pages

import (
	"strconv"

	"grz/html/elements"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
)

// journalFormFields décrit le formulaire de création legacy d'une entrée de
// journal : une date et du markdown libre — pas d'identifiant, pas de tags
// (l'identité de la note est la date).
var journalFormFields = []elements.ChampFormulaire{
	{Nom: "date", Type: "date", Label: "Date du journal :"},
	{Nom: "content", Type: "textarea", Label: "Note (markdown) :", Rows: 14, Images: true},
}

// FormulaireJournal transporte l'état d'un formulaire de journal rendu
// après une erreur : valeurs déjà saisies (clé = name du champ) et message
// à afficher dans la zone #reponse-serveur.
type FormulaireJournal struct {
	Valeurs map[string]string
	Message gomponents.Node
}

// PageJournalCreateWith affiche le formulaire d'entrée du journal avec les
// valeurs fournies (la date du jour est posée par l'adapter).
func PageJournalCreateWith(currentPath string, form FormulaireJournal) gomponents.Node {
	champs := withJournalValues(journalFormFields, form.Valeurs)
	return formPage(currentPath, "Nouvelle entrée du journal", "/journal", champs, form.Message)
}

// PageJournalEdit affiche le formulaire d'édition d'un jour : le formulaire
// legacy pour une note simple, ou un formulaire multi-entrées structuré
// (heure, type, KB liée, contenu) dès que le jour porte des métadonnées.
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
// conservant les valeurs saisies et le message de validation (flux sans
// JavaScript). La date repart telle quelle même si elle est fautive (elle
// est lecture seule dans ce formulaire).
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

// journalKBChoices rend les options du sélecteur de KB liée : « Aucune KB
// liée », puis les IDs connus, puis la valeur sélectionnée si elle a disparu
// de la liste (KB supprimée entre-temps) pour ne pas perdre la métadonnée.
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
				Nom: prefix + "content", Type: "textarea", Label: "Contenu (markdown) :",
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
