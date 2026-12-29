package pages

import (
	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageJournalEntry affiche un jour de journal comme une note libre datée
// (inspiré Logseq) : titre en clair, entrées (legacy ou enrichies : heure,
// type, KB liée), navigation jour précédent / suivant, actions Modifier et
// Supprimer.
func PageJournalEntry(currentPath string, page dto.JournalEntryPage) gomponents.Node {
	entry := page.Entry
	date := entry.Date

	content := []gomponents.Node{
		Div(Class("max-w-[1600px] mx-auto px-6 pt-5"),
			Div(Class("max-w-3xl flex justify-end gap-2"),
				secondaryAction("/journal/"+date+"/edit", "Modifier"),
				secondaryAction("/journal", "Retour"),
				deleteJournalButton(date),
			),
		),
		Div(Class("max-w-[1600px] mx-auto px-6 pb-6"),
			Div(Class("max-w-3xl bg-g-widget rounded-xl border border-g-border px-8 py-8 space-y-6"),
				H1(Class("text-2xl font-semibold tracking-tight text-g-hi"),
					Time(gomponents.Attr("datetime", date), gomponents.Text(formatDateFR(date)))),
				entryBody(entry, page.KnownIDs),
			),
		),
		journalNav(page),
	}

	return layout("Journal du "+formatDateFR(date), currentPath, content)
}

// entryBody rend le contenu d'un jour : une note legacy reste un bloc de
// markdown simple ; un jour enrichi liste ses entrées avec heure, badge de
// type et KB liée cliquable.
func entryBody(day domainjournal.Day, knownIDs []string) gomponents.Node {
	if day.Legacy() {
		return mdBody(day.Items[0].Content, knownIDs)
	}
	items := make([]gomponents.Node, 0, len(day.Items))
	for _, item := range day.Items {
		items = append(items, journalItemRow(item, knownIDs))
	}
	return Div(Class("space-y-5"), gomponents.Group(items))
}

// journalNav rend la navigation inter-journaux du détail : le jour
// précédent (plus ancien) à gauche, le suivant (plus récent) à droite. Un
// voisin absent laisse un pourtour invisible pour garder l'alignement.
func journalNav(page dto.JournalEntryPage) gomponents.Node {
	var prev, next gomponents.Node
	if page.Prev != "" {
		prev = A(Href("/journal/"+page.Prev),
			Class("nord-btn-secondary"),
			gomponents.Text("‹ Jour précédent"),
		)
	} else {
		prev = Span(Class("px-3 py-1.5 text-xs opacity-0 select-none"), gomponents.Text("‹ Jour précédent"))
	}
	if page.Next != "" {
		next = A(Href("/journal/"+page.Next),
			Class("nord-btn-secondary"),
			gomponents.Text("Jour suivant ›"),
		)
	} else {
		next = Span(Class("px-3 py-1.5 text-xs opacity-0 select-none"), gomponents.Text("Jour suivant ›"))
	}
	return Div(Class("max-w-[1600px] mx-auto px-6 pb-12"),
		Div(Class("max-w-3xl flex justify-between"), prev, next),
	)
}

// deleteJournalButton est le bouton de suppression d'une entrée journal :
// formulaire natif POST /journal/delete (fonctionne sans JavaScript) et
// htmx, avec confirmation en ligne (data-delete-trigger / confirm / cancel)
// — aucun dialogue navigateur.
func deleteJournalButton(date string) gomponents.Node {
	return Form(
		Action("/journal/delete"),
		Method("post"),
		Class("delete-form"),
		gomponents.Attr("hx-post", "/journal/delete"),
		gomponents.Attr("hx-disabled-elt", "find button"),
		Input(Type("hidden"), Name("date"), Value(date)),
		Button(Type("submit"),
			Class("nord-btn-danger delete-trigger"),
			Data("delete-trigger", "1"),
			gomponents.Text("Supprimer"),
		),
		Span(Class("delete-confirm hidden"),
			Data("delete-confirm", "1"),
			Span(Class("text-xs text-g-text"),
				gomponents.Text("Supprimer la note du "+formatDateFR(date)+" ?")),
			Button(Type("submit"),
				Class("nord-btn-danger"),
				gomponents.Text("Confirmer"),
			),
			Button(Type("button"),
				Class("nord-btn-secondary"),
				Data("delete-cancel", "1"),
				gomponents.Text("Annuler"),
			),
		),
	)
}
