package pages

import (
	"net/url"
	"strings"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageKBDetail affiche une KB comme une note : titre mono, tags en pills
// sous le titre, fiches liées, KB liées (tags + liens explicites). La forme
// suit le contenu réel : une section sans matière (Erreur/Notes/Résolution)
// ne s'affiche pas, de sorte qu'une KB créée en mode libre garde sa forme
// d'origine jusqu'à ce qu'elle soit complétée.
func PageKBDetail(currentPath string, detail dto.KBDetail) gomponents.Node {
	k := detail.KB

	return layout("KB "+k.ID, currentPath, []gomponents.Node{
		// Barre d'actions discrète au-dessus de la fiche : Modifier, copie
		// du lien, navigation graphe/accueil et suppression avec
		// confirmation en ligne.
		Div(Class("max-w-[1600px] mx-auto px-6 pt-5"),
			Div(Class("max-w-3xl"),
				kbActions(k,
					secondaryAction("/kb/graph", "Graphe"),
					secondaryAction("/", "Retour"),
				),
			),
		),

		Note(k.ID, k.Tags, detailSections(detail)...),
	})
}

// detailSections assemble les sections partagées entre la page détail et le
// fragment du tiroir : Erreur / Symptôme (titre Aurora Red accessible),
// Notes & cause racine, Résolution, Fiches liées (wikilinks sortants +
// rétroliens) puis KB liées. Les sections vides ne sont pas rendues.
func detailSections(detail dto.KBDetail) []gomponents.Node {
	k := detail.KB
	sections := make([]gomponents.Node, 0, 5)
	if strings.TrimSpace(k.Erreur) != "" {
		sections = append(sections, errorSection(k.Erreur))
	}
	if strings.TrimSpace(k.Notes) != "" {
		sections = append(sections, noteSection("Notes & cause racine", mdBody(k.Notes, detail.KnownIDs)))
	}
	if strings.TrimSpace(k.Resolution) != "" {
		sections = append(sections, noteSection("Résolution", mdBody(k.Resolution, detail.KnownIDs)))
	}
	sections = append(sections, linkedSection(detail))
	if len(detail.JournalBacklinks) > 0 {
		sections = append(sections, journalBacklinksSection(detail.JournalBacklinks))
	}
	sections = append(sections, relatedSection(detail.Related, detail.Neighbors))
	return sections
}

// journalBacklinksSection rend les entrées du journal qui citent la KB :
// date cliquable, heure et type éventuels, extrait court du contenu. La
// section n'est ajoutée par detailSections que lorsqu'elle a de la matière.
func journalBacklinksSection(backlinks []domainjournal.Backlink) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(backlinks))
	for _, backlink := range backlinks {
		item := backlink.Item
		meta := []gomponents.Node{
			A(Href("/journal/"+backlink.Date),
				Class("font-mono text-xs text-g-accent-text font-semibold tabular-nums hover:underline"),
				Time(gomponents.Attr("datetime", backlink.Date), gomponents.Text(backlink.Date)),
			),
			Span(Class("text-xs text-g-text"), gomponents.Text(formatDateFR(backlink.Date))),
		}
		if item.Time != "" {
			meta = append(meta, Time(
				gomponents.Attr("datetime", item.Time),
				Class("font-mono text-xs font-semibold text-g-hi tabular-nums"),
				gomponents.Text(item.Time),
			))
		}
		meta = append(meta, journalKindBadge(item.Kind))
		rows = append(rows, Div(Class("py-1.5 space-y-1"),
			Div(Class("flex items-center gap-2 flex-wrap"), gomponents.Group(meta)),
			P(Class("text-sm text-g-hi break-words leading-relaxed"),
				gomponents.Text(journalBacklinkExcerpt(item.Content))),
		))
	}
	return noteSection("Journal lié",
		Div(Class("divide-y divide-g-sep"), gomponents.Group(rows)),
	)
}

// journalBacklinkExcerpt normalise les espaces et borne l'extrait affiché
// d'une entrée du journal pour garder la fiche lisible.
func journalBacklinkExcerpt(content string) string {
	text := strings.Join(strings.Fields(content), " ")
	const maxRunes = 160
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return string(runes[:maxRunes]) + " …"
}

// errorSection rend la trace brute de l'Erreur / du Symptôme : titre en
// Aurora Red accessible (g-negative-text), bouton Copier et bloc monospace
// contrasté sur la surface de code.
func errorSection(texte string) gomponents.Node {
	return Div(Class("space-y-1.5"),
		Div(Class("flex items-center justify-between gap-2"),
			H2(Class("text-sm font-semibold text-g-negative-text"), gomponents.Text("Erreur / Symptôme")),
			copyPreButton("Copier le message d'erreur"),
		),
		monoBody(texte),
	)
}

// copyPreButton : bouton compact de copie d'un bloc <pre> voisin (câblé par
// le script global uiActionsScript, délégué sur [data-copy-pre]).
func copyPreButton(ariaLabel string) gomponents.Node {
	return Button(
		Type("button"),
		Class("copy-inline-btn"),
		Data("copy-pre", "1"),
		gomponents.Attr("aria-label", ariaLabel),
		gomponents.Text("Copier"),
	)
}

// kbActions : barre d'actions d'une fiche (page détail et tiroir) —
// Modifier, Copier le lien, actions extra éventuelles (Graphe, Retour) et
// Supprimer avec confirmation en ligne.
func kbActions(k kb.KB, extras ...gomponents.Node) gomponents.Node {
	items := []gomponents.Node{
		secondaryAction("/kb/edit?id="+k.ID, "Modifier"),
		copyLinkButton(k.ID),
	}
	items = append(items, extras...)
	items = append(items, deleteButton(k.ID))
	return Div(Class("flex justify-end items-center gap-2 flex-wrap"),
		gomponents.Group(items),
	)
}

// copyLinkButton : bouton de copie du lien permanent de la fiche (câblé
// par uiActionsScript sur [data-copy-link]).
func copyLinkButton(id string) gomponents.Node {
	return Button(
		Type("button"),
		Class("nord-btn-secondary"),
		Data("copy-link", id),
		gomponents.Attr("aria-label", "Copier le lien de la KB"),
		gomponents.Text("Copier le lien"),
	)
}

// deleteButton est le formulaire de suppression d'une KB : natif POST
// /kb/delete (fonctionne sans JavaScript) et htmx, avec confirmation en
// ligne — le premier clic sur Supprimer révèle le bloc de confirmation
// (Confirmer / Annuler) sans dialogue navigateur.
func deleteButton(id string) gomponents.Node {
	return Form(
		Action("/kb/delete"),
		Method("post"),
		Class("delete-form"),
		gomponents.Attr("hx-post", "/kb/delete"),
		gomponents.Attr("hx-disabled-elt", "find button"),
		// La valeur est échappée par gomponents (attribut sûr).
		Input(Type("hidden"), Name("id"), Value(id)),
		Button(Type("submit"),
			Class("nord-btn-danger delete-trigger"),
			Data("delete-trigger", "1"),
			gomponents.Text("Supprimer"),
		),
		Span(Class("delete-confirm hidden"),
			Data("delete-confirm", "1"),
			Span(Class("text-xs text-g-text"),
				gomponents.Text("Supprimer définitivement "+id+" ?")),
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

// secondaryAction est un bouton d'action secondaire Nord (surface g-block
// bordée).
func secondaryAction(href, label string) gomponents.Node {
	return A(Href(href),
		Class("nord-btn-secondary"),
		gomponents.Text(label),
	)
}

// serviceNowURL construit l'URL de l'article ServiceNow d'une KB.
func serviceNowURL(id string) string {
	return "https://airbus.service-now.com/kb_view.do?sysparm_article=" + url.QueryEscape(id)
}

// serviceNowLink rend un lien vers l'article ServiceNow d'une KB : ouverture
// dans un nouvel onglet, dont le libellé et le style sont fournis par
// l'appelant (titre de note vs entrée des KB liées).
func serviceNowLink(id, label, class string) gomponents.Node {
	return A(
		Href(serviceNowURL(id)),
		Target("_blank"),
		Rel("noopener noreferrer"),
		Class(class),
		gomponents.Text(label),
	)
}

// noteTitle : le titre de note est un H1 (sémantique). Pour un ID de KB,
// le texte est un lien vers l'article ServiceNow, héritant la couleur du h1.
func noteTitle(titre string) gomponents.Node {
	if strings.HasPrefix(titre, "KB") {
		return H1(Class("font-mono text-xl font-semibold text-g-hi"),
			serviceNowLink(titre, titre, "hover:underline"))
	}
	return H1(Class("font-mono text-xl font-semibold text-g-hi"), gomponents.Text(titre))
}

// Note est le conteneur d'une note : titre mono + tags en pills, puis les sections.
func Note(titre string, tags []string, sections ...gomponents.Node) gomponents.Node {
	var sousTitre []gomponents.Node
	if len(tags) > 0 {
		sousTitre = append(sousTitre, tagBadges(tags))
	}

	return Div(Class("max-w-[1600px] mx-auto px-6 pb-10"),
		Div(Class("max-w-3xl bg-g-widget rounded-xl border border-g-border px-8 py-8 space-y-6"),
			Div(Class("space-y-2"),
				noteTitle(titre),
				gomponents.Group(sousTitre),
			),
			gomponents.Group(sections),
		),
	)
}

// monoBody rend le corps de la section Erreur : un <pre> monospace
// (traces de pile alignées, frappées ligne à ligne), texte échappé par
// gomponents.Text. Vide → « — vide — ».
func monoBody(texte string) gomponents.Node {
	if strings.TrimSpace(texte) == "" {
		return I(Class("text-g-text"), gomponents.Text("— vide —"))
	}
	return Pre(Class("font-mono text-xs leading-relaxed whitespace-pre-wrap break-words text-g-hi bg-g-code border border-g-border rounded-md p-3"),
		gomponents.Text(texte))
}

// mdBody rend une section Notes/Résolution comme du markdown sûr (classe
// « md » pour les styles). knownIDs résout les liens wiki [[ID]] : nil rend
// tous les liens existants, une liste active la détection des liens morts.
// Vide → « — vide — ».
func mdBody(texte string, knownIDs []string) gomponents.Node {
	if strings.TrimSpace(texte) == "" {
		return I(Class("text-g-text"), gomponents.Text("— vide —"))
	}
	return mdToNodeWithKnown(texte, knownIDs)
}

// noteSection rend une section : petit titre gras + corps. Les sections sont
// séparées par l'espace seul (pas de bordure) pour rester minimalistes.
func noteSection(titre string, body gomponents.Node) gomponents.Node {
	return Div(Class("space-y-1.5"),
		H2(Class("text-sm font-semibold text-g-hi"), gomponents.Text(titre)),
		body,
	)
}

// linkedSection rend la section « Fiches liées » : wikilinks sortants
// ([[...]]) puis références entrantes (rétroliens orientés). Toutes les
// entrées sont cliquables (le tiroir recharge le fragment sur place).
// Le libellé « Références liées » est conservé pour les rétroliens.
func linkedSection(detail dto.KBDetail) gomponents.Node {
	k := detail.KB
	known := make(map[string]struct{}, len(detail.KnownIDs))
	for _, id := range detail.KnownIDs {
		known[id] = struct{}{}
	}

	var blocks []gomponents.Node
	outgoing := kb.LinkTargets(k)
	if len(outgoing) > 0 {
		seen := make(map[string]bool, len(outgoing))
		var rows []gomponents.Node
		for _, target := range outgoing {
			if seen[target] {
				continue
			}
			seen[target] = true
			cls := "font-mono text-sm font-semibold text-g-accent-text hover:underline"
			if len(detail.KnownIDs) > 0 {
				if _, ok := known[target]; !ok {
					cls = "font-mono text-sm font-semibold text-g-negative-text hover:underline"
				}
			}
			rows = append(rows, Div(Class("py-1.5"),
				A(Href("/kb/detail?id="+url.QueryEscape(target)),
					Class(cls),
					gomponents.Text(target),
				),
			))
		}
		blocks = append(blocks, Div(Class("space-y-1"),
			P(Class("text-xs text-g-text"), gomponents.Text("Wikilinks sortants")),
			Div(Class("divide-y divide-g-sep"), gomponents.Group(rows)),
		))
	}

	if len(detail.Backlinks) > 0 {
		var rows []gomponents.Node
		for _, b := range detail.Backlinks {
			rows = append(rows, kbEntry(b))
		}
		blocks = append(blocks, Div(Class("space-y-1"),
			P(Class("text-xs text-g-text"), gomponents.Text("Références liées")),
			Div(Class("divide-y divide-g-sep"), gomponents.Group(rows)),
		))
	}

	if len(blocks) == 0 {
		blocks = append(blocks, I(Class("text-g-text"), gomponents.Text("Aucune fiche liée")))
	}

	return Div(Class("space-y-1.5"),
		H2(Class("text-sm font-semibold text-g-hi"), gomponents.Text("Fiches liées")),
		gomponents.Group(blocks),
	)
}

// kbEntry rend une KB dans une liste : lien interne, article ServiceNow et
// extrait de l'erreur.
func kbEntry(k kb.KB) gomponents.Node {
	return kbEntryWithBadge(k, false)
}

// kbEntryWithBadge rend une KB dans une liste ; linked ajoute un badge
// « lien » signalant une KB citée avec [[...]] sans partager de tag.
func kbEntryWithBadge(k kb.KB, linked bool) gomponents.Node {
	var badges []gomponents.Node
	if linked {
		badges = append(badges, Span(
			Class("inline-block px-2 py-0.5 rounded-md border border-g-border bg-g-block text-g-text text-xs"),
			gomponents.Attr("title", "Lien explicite [[…]]"),
			gomponents.Text("lien"),
		))
	}
	return Div(Class("py-1.5"),
		Div(Class("flex items-baseline gap-2 flex-wrap"),
			// Navigation interne bidirectionnelle, conservée.
			A(Href("/kb/detail?id="+k.ID),
				Class("font-mono text-g-accent-text font-semibold hover:underline"),
				gomponents.Text(k.ID),
			),
			// Article ServiceNow de la KB liée, en lien secondaire.
			serviceNowLink(k.ID, "ServiceNow ↗",
				"text-xs text-g-text hover:text-g-hi hover:underline"),
			gomponents.Group(badges),
		),
		Div(Class("text-g-text text-xs"), gomponents.Text(firstLine(k.Erreur))),
	)
}

// relatedSection liste les KB liées à la KB principale : celles qui partagent
// un tag et celles qu'elle cite explicitement avec [[...]] (badge « lien »).
// Les liens entrants vivent dans « Fiches liées » (Références liées), jamais
// dupliqués ici.
func relatedSection(related, neighbors []kb.KB) gomponents.Node {
	if len(neighbors) == 0 {
		return noteSection("KB liées",
			I(Class("text-g-text"), gomponents.Text("Aucune KB liée")),
		)
	}

	relatedIDs := make(map[string]struct{}, len(related))
	for _, k := range related {
		relatedIDs[k.ID] = struct{}{}
	}

	var choices []gomponents.Node
	for _, k := range neighbors {
		_, sharesTag := relatedIDs[k.ID]
		choices = append(choices, kbEntryWithBadge(k, !sharesTag))
	}

	return noteSection("KB liées",
		Div(Class("divide-y divide-g-sep"), gomponents.Group(choices)),
	)
}
