package pages

import (
	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageJournalEntry affiche un jour de journal comme une note libre datée :
// titre en clair, entrées (legacy ou enrichies), navigation jour
// précédent / suivant, actions Modifier, Retour et Supprimer (confirmation
// inline).
func PageJournalEntry(currentPath string, page dto.JournalEntryPage) gomponents.Node {
	entry := page.Entry
	date := entry.Date

	content := []gomponents.Node{
		Div(Class("detail-page"),
			Div(Class("detail-topbar"),
				A(Href("/journal"), Class("btn btn-ghost btn-sm"), gomponents.Text("‹ Retour au journal")),
				Div(Class("journal-entry-actions"),
					secondaryAction("/journal/"+date+"/edit", "Modifier"),
					deleteJournalButton(date),
				),
			),
			Article(Class("journal-day journal-day-detail"),
				Div(Class("journal-day-head"),
					H1(Class("journal-date-link"),
						Time(gomponents.Attr("datetime", date), gomponents.Text(formatDateFR(date)))),
				),
				Div(Class("journal-day-items"), entryBody(entry, page.KnownIDs)),
			),
			journalNav(page),
		),
	}
	return layout("Journal du "+formatDateFR(date), currentPath, content)
}

// entryBody rend le contenu d'un jour : note legacy en Markdown simple ou
// entrées enrichies (heure, type, KB liée).
func entryBody(day domainjournal.Day, knownIDs []string) gomponents.Node {
	if day.Legacy() {
		return Div(Class("journal-item"), mdBody(day.Items[0].Content, knownIDs))
	}
	items := make([]gomponents.Node, 0, len(day.Items))
	for _, item := range day.Items {
		items = append(items, Div(Class("journal-item"),
			Data("journal-kind", string(item.Kind)),
			journalItemMeta(item),
			mdBody(item.Content, knownIDs),
		))
	}
	return gomponents.Group(items)
}

// journalNav rend la navigation entre jours (précédent / suivant).
func journalNav(page dto.JournalEntryPage) gomponents.Node {
	var prev, next gomponents.Node
	if page.Prev != "" {
		prev = A(Href("/journal/"+page.Prev), Class("btn btn-secondary"), gomponents.Text("‹ Jour précédent"))
	} else {
		prev = Span(Class("nav-placeholder"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("‹ Jour précédent"))
	}
	if page.Next != "" {
		next = A(Href("/journal/"+page.Next), Class("btn btn-secondary"), gomponents.Text("Jour suivant ›"))
	} else {
		next = Span(Class("nav-placeholder"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("Jour suivant ›"))
	}
	return Div(Class("journal-nav"), prev, next)
}

// deleteJournalButton : suppression d'une entrée journal avec confirmation
// en ligne (aucun dialogue navigateur).
func deleteJournalButton(date string) gomponents.Node {
	return Form(
		Action("/journal/delete"),
		Method("post"),
		Class("delete-form"),
		Input(Type("hidden"), Name("date"), Value(date)),
		Button(Type("submit"), Class("btn btn-ghost btn-sm danger-link"), Data("delete-trigger", "1"), gomponents.Text("Supprimer")),
		Span(Class("delete-confirm"), Data("delete-confirm", "1"), gomponents.Attr("hidden"),
			Span(Class("delete-confirm-text"), gomponents.Text("Supprimer la note du "+formatDateFR(date)+" ?")),
			Button(Type("submit"), Class("btn btn-danger btn-sm"), gomponents.Text("Confirmer")),
			Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("delete-cancel", "1"), gomponents.Text("Annuler")),
		),
	)
}
