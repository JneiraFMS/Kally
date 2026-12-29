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

// PageKBDetail affiche une KB en pleine page (lien permanent /kb/detail) :
// barre d'actions puis lecteur complet.
func PageKBDetail(currentPath string, detail dto.KBDetail) gomponents.Node {
	k := detail.KB
	return layout("KB "+k.ID, currentPath, []gomponents.Node{
		Div(Class("detail-page"),
			Div(Class("detail-topbar"),
				A(Href("/"), Class("btn btn-ghost btn-sm"), gomponents.Text("‹ Retour aux fiches")),
				Div(Class("kb-reader-actions"),
					secondaryAction("/kb/graph?node="+url.QueryEscape(k.ID), "Graphe"),
					copyLinkButton(k.ID),
				),
			),
			Div(Class("detail-reader"),
				kbReaderPanel(detail),
			),
		),
	})
}

// PageKBDetailPanel est le FRAGMENT servi par GET /kb/panel et chargé par
// kb.js dans le lecteur split ou le tiroir : aucun layout, aucune nav.
func PageKBDetailPanel(detail dto.KBDetail) gomponents.Node {
	return kbReaderPanel(detail)
}

// kbReaderPanel assemble le lecteur KB complet (page détail, split, tiroir) :
// barre d'actions (ID + lien externe, Wikilink, Graphe, Modifier), titre et
// métadonnées en ligne, alerte doublon, symptôme, notes, résolution,
// connexions et suppression discrète en pied.
func kbReaderPanel(detail dto.KBDetail) gomponents.Node {
	k := detail.KB
	status, _ := completeness(k)
	readerStatus := "Fiche à compléter"
	if status == "complete" {
		readerStatus = "Fiche complète"
	}
	title, fallback := cardTitle(k)

	// Barre d'actions : ID, lien externe, copy [[ID]], Graphe, Modifier.
	bar := []gomponents.Node{
		Span(Class("kb-reader-id mono"), gomponents.Text(k.ID)),
		externalLinkFor(k),
	}
	if module := moduleKB(k); module != "" {
		bar = append(bar, Span(Class("meta-sep"), gomponents.Text("·")), Span(Class("kb-reader-module"), gomponents.Text(module)))
	}
	actions := []gomponents.Node{
		Button(
			Type("button"),
			Class("btn btn-ghost btn-sm"),
			Data("copy-wikilink", "[["+k.ID+"]]"),
			gomponents.Attr("aria-label", "Copier le wikilink [["+k.ID+"]]"),
			gomponents.Text("[[…]] Wikilink"),
		),
		A(Href("/kb/graph?node="+url.QueryEscape(k.ID)), Class("btn btn-ghost btn-sm"), gomponents.Text("Graphe")),
		A(Href("/kb/edit?id="+url.QueryEscape(k.ID)), Class("btn btn-ghost btn-sm"), gomponents.Text("Modifier")),
	}

	// Ligne de métadonnées en texte nu, séparée par des points médians.
	meta := []gomponents.Node{
		Span(Class("kb-state kb-state-"+status), gomponents.Text(readerStatus)),
	}
	addMeta := func(nodes ...gomponents.Node) {
		meta = append(meta, Span(Class("meta-sep"), gomponents.Attr("aria-hidden", "true"), gomponents.Text("·")))
		meta = append(meta, nodes...)
	}
	if module := moduleKB(k); module != "" {
		addMeta(Span(Class("kb-reader-meta-item"), gomponents.Text(module)))
	}
	for _, tag := range k.Tags {
		addMeta(A(Href("/?tag="+url.QueryEscape(tag)), Class("tag-link mono"), gomponents.Text(tag)))
	}
	for _, code := range kBTcodes(k) {
		addMeta(Button(
			Type("button"),
			Class("tcode-plain mono"),
			Data("tcode", code),
			gomponents.Attr("aria-label", "Copier la commande SAP /n"+code),
			Span(Class("tcode-chip-label"), gomponents.Text("/n"+code)),
		))
	}
	if !k.Modified.IsZero() {
		addMeta(Span(Class("kb-reader-updated"), gomponents.Text("Mis à jour ")),
			Time(gomponents.Attr("datetime", k.Modified.Format("2006-01-02")), Class("tabular"), gomponents.Text(k.Modified.Format("2006-01-02"))))
	}

	nodes := []gomponents.Node{
		Div(Class("kb-reader-bar"),
			Div(Class("kb-reader-idgroup"), gomponents.Group(bar)),
			Nav(Class("kb-reader-actions"), gomponents.Attr("aria-label", "Actions de la fiche"), gomponents.Group(actions)),
		),
		H1(Class("kb-reader-title"+map[bool]string{true: " is-fallback", false: ""}[fallback]), gomponents.Text(title)),
		P(Class("kb-reader-meta"), gomponents.Group(meta)),
	}

	if len(detail.Duplicates) > 0 {
		dupLinks := make([]gomponents.Node, 0, len(detail.Duplicates)*2)
		for i, id := range detail.Duplicates {
			if i > 0 {
				dupLinks = append(dupLinks, gomponents.Text(", "))
			}
			dupLinks = append(dupLinks, A(Href("/kb/detail?id="+url.QueryEscape(id)), Class("dup-link mono"), gomponents.Text(id)))
		}
		nodes = append(nodes, Div(Class("kb-dup-warning"), Role("note"),
			Span(Class("kb-dup-label"), gomponents.Text("Symptôme identique dans ")),
			gomponents.Group(dupLinks),
			Span(Class("kb-dup-label"), gomponents.Text(" — pensez à consolider les fiches.")),
		))
	}

	nodes = append(nodes, symptomSection(k.Erreur))
	nodes = append(nodes, readerNotesSection(k, detail.KnownIDs))
	nodes = append(nodes, readerResolutionSection(k, detail.KnownIDs))
	nodes = append(nodes, connectionsSection(detail))
	nodes = append(nodes, readerDeleteFooter(k.ID))

	return Article(
		ID("kb-panel"),
		Class("kb-reader"),
		Data("kb-id", k.ID),
		Data("kb-module", moduleKB(k)),
		Data("complete", boolToStr(kb.IsComplete(k))),
		gomponents.Group(nodes),
	)
}

// externalLinkFor rend le lien externe de la fiche : Lien externe saisi
// sinon article ServiceNow dérivé de l'ID.
func externalLinkFor(k kb.KB) gomponents.Node {
	href := strings.TrimSpace(k.Link)
	label := "Lien externe"
	if href == "" {
		href = serviceNowURL(k.ID)
		label = "ServiceNow"
	}
	return A(
		Href(href),
		Target("_blank"),
		Rel("noopener noreferrer"),
		Class("kb-reader-ext"),
		Span(gomponents.Text(label)),
		iconExternal(12),
	)
}

// readerSection construit une section du lecteur avec titre et actions
// optionnelles.
func readerSection(id, title, headingClass string, headExtra gomponents.Node, body gomponents.Node) gomponents.Node {
	cls := "reader-section-title"
	if headingClass != "" {
		cls += " " + headingClass
	}
	return Section(Class("reader-section"), ID(id),
		Div(Class("reader-section-head"),
			H2(Class(cls), gomponents.Text(title)),
			headExtra,
		),
		body,
	)
}

// symptomSection rend la section « Symptôme / message d'erreur » sur fond
// --danger-soft avec bouton Copier le message.
func symptomSection(erreur string) gomponents.Node {
	if strings.TrimSpace(erreur) == "" {
		return nil
	}
	return readerSection("kb-section-error", "Symptôme / message d'erreur", "is-danger",
		Button(
			Type("button"),
			Class("btn btn-ghost btn-sm"),
			Data("copy-target", "#kb-error-text"),
			Data("copy-toast", "Message d'erreur copié"),
			gomponents.Text("Copier le message"),
		),
		Pre(ID("kb-error-text"), Class("kb-error-box mono"), gomponents.Text(erreur)),
	)
}

// readerNotesSection rend « Notes & diagnostic » en Markdown sécurisé.
func readerNotesSection(k kb.KB, knownIDs []string) gomponents.Node {
	body := mdBody(k.Notes, knownIDs)
	if strings.TrimSpace(k.Notes) == "" {
		body = P(Class("reader-empty-inline"), gomponents.Text("Aucune note de diagnostic pour l'instant."))
	}
	return readerSection("kb-section-notes", "Notes & diagnostic", "", nil, body)
}

// readerResolutionSection rend « Résolution & modèle de réponse » avec
// Copier la réponse ; vide → état vide actionnable « Compléter la fiche ».
func readerResolutionSection(k kb.KB, knownIDs []string) gomponents.Node {
	if strings.TrimSpace(k.Resolution) == "" {
		return readerSection("kb-section-resolution", "Résolution & modèle de réponse", "", nil,
			Div(Class("reader-empty-state"),
				P(Class("reader-empty-inline"), gomponents.Text("Aucune résolution enregistrée : complétez la fiche pour capitaliser la solution et le modèle de réponse.")),
				A(Href("/kb/edit?id="+url.QueryEscape(k.ID)), Class("btn btn-secondary btn-sm"), gomponents.Text("Compléter la fiche")),
			),
		)
	}
	body := Div(ID("kb-resolution-text"), mdBody(k.Resolution, knownIDs))
	return readerSection("kb-section-resolution", "Résolution & modèle de réponse", "",
		Button(
			Type("button"),
			Class("btn btn-ghost btn-sm"),
			Data("copy-target", "#kb-resolution-text"),
			Data("copy-toast", "Réponse copiée"),
			gomponents.Text("Copier la réponse"),
		),
		Div(Class("reader-resolution-box"), body),
	)
}

// connectionsSection rend « Connexions & contexte » : liens sortants [[…]],
// rétroliens entrants et mentions du journal.
func connectionsSection(detail dto.KBDetail) gomponents.Node {
	k := detail.KB
	known := make(map[string]struct{}, len(detail.KnownIDs))
	for _, id := range detail.KnownIDs {
		known[id] = struct{}{}
	}

	var groups []gomponents.Node
	outgoing := dedupe(kb.LinkTargets(k))
	if len(outgoing) > 0 {
		rows := make([]gomponents.Node, 0, len(outgoing))
		for _, target := range outgoing {
			cls := "conn-link mono"
			if len(detail.KnownIDs) > 0 {
				if _, ok := known[target]; !ok {
					cls += " is-missing"
				}
			}
			rows = append(rows, Li(
				A(Href("/kb/detail?id="+url.QueryEscape(target)), Class(cls), gomponents.Text(target)),
			))
		}
		groups = append(groups, Div(Class("conn-group"),
			H3(Class("conn-title"), gomponents.Text("Liens sortants")),
			Ul(Class("conn-list"), gomponents.Group(rows)),
		))
	}
	if len(detail.Backlinks) > 0 {
		rows := make([]gomponents.Node, 0, len(detail.Backlinks))
		for _, b := range detail.Backlinks {
			rows = append(rows, Li(Class("conn-item"),
				A(Href("/kb/detail?id="+url.QueryEscape(b.ID)), Class("conn-link mono"), gomponents.Text(b.ID)),
				Span(Class("conn-excerpt"), gomponents.Text(firstLine(b.Erreur))),
			))
		}
		groups = append(groups, Div(Class("conn-group"),
			H3(Class("conn-title"), gomponents.Text("Fiches entrantes")),
			Ul(Class("conn-list"), gomponents.Group(rows)),
		))
	}
	if len(detail.JournalBacklinks) > 0 {
		groups = append(groups, journalBacklinksGroup(detail.JournalBacklinks))
	}
	groups = append(groups, relatedGroup(detail))
	if len(groups) == 0 {
		groups = append(groups, P(Class("reader-empty-inline"), gomponents.Text("Aucune connexion pour l'instant.")))
	}

	return Section(Class("reader-section"), ID("kb-section-connections"),
		Div(Class("reader-section-head"),
			H2(Class("reader-section-title"), gomponents.Text("Connexions & contexte")),
		),
		Div(Class("conn-grid"), gomponents.Group(groups)),
	)
}

// relatedGroup liste les KB liées (tag partagé ou wikilink sortant) dans la
// section Connexions ; les liens entrants restent dans leur groupe dédié.
func relatedGroup(detail dto.KBDetail) gomponents.Node {
	if len(detail.Neighbors) == 0 {
		return Div(Class("conn-group"),
			H3(Class("conn-title"), gomponents.Text("KB liées")),
			P(Class("reader-empty-inline"), gomponents.Text("Aucune KB liée")),
		)
	}
	relatedIDs := make(map[string]struct{}, len(detail.Related))
	for _, k := range detail.Related {
		relatedIDs[k.ID] = struct{}{}
	}
	rows := make([]gomponents.Node, 0, len(detail.Neighbors))
	for _, k := range detail.Neighbors {
		_, sharesTag := relatedIDs[k.ID]
		rows = append(rows, kbEntryWithBadge(k, !sharesTag))
	}
	return Div(Class("conn-group"),
		H3(Class("conn-title"), gomponents.Text("KB liées")),
		Ul(Class("conn-list"), gomponents.Group(rows)),
	)
}

func dedupe(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if v == "" || seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// journalBacklinksGroup rend les mentions du journal dans la section
// Connexions.
func journalBacklinksGroup(backlinks []domainjournal.Backlink) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(backlinks))
	for _, backlink := range backlinks {
		item := backlink.Item
		meta := []gomponents.Node{
			A(Href("/journal/"+backlink.Date), Class("conn-link mono tabular"),
				Time(gomponents.Attr("datetime", backlink.Date), gomponents.Text(backlink.Date))),
			Span(Class("conn-kind"), gomponents.Text(kindLabel(item.Kind))),
		}
		if item.Time != "" {
			meta = append(meta, Time(gomponents.Attr("datetime", item.Time), Class("conn-time mono tabular"), gomponents.Text(item.Time)))
		}
		rows = append(rows, Li(Class("conn-item"),
			Span(Class("conn-meta"), gomponents.Group(meta)),
			Span(Class("conn-excerpt"), gomponents.Text(journalBacklinkExcerpt(item.Content))),
		))
	}
	return Div(Class("conn-group"),
		H3(Class("conn-title"), gomponents.Text("Mentions dans le journal")),
		Ul(Class("conn-list"), gomponents.Group(rows)),
	)
}

// journalBacklinkExcerpt normalise les espaces et borne l'extrait affiché.
func journalBacklinkExcerpt(content string) string {
	text := strings.Join(strings.Fields(content), " ")
	const maxRunes = 160
	runes := []rune(text)
	if len(runes) <= maxRunes {
		return text
	}
	return string(runes[:maxRunes]) + " …"
}

// readerDeleteFooter : suppression discrète en pied de fiche avec
// confirmation inline (Confirmer / Annuler), sans dialogue navigateur.
func readerDeleteFooter(id string) gomponents.Node {
	return Footer(Class("kb-reader-foot"),
		Form(
			Action("/kb/delete"),
			Method("post"),
			Class("delete-form"),
			Input(Type("hidden"), Name("id"), Value(id)),
			Button(Type("submit"), Class("btn btn-ghost btn-sm danger-link"), Data("delete-trigger", "1"), gomponents.Text("Supprimer la fiche")),
			Span(Class("delete-confirm"), Data("delete-confirm", "1"), gomponents.Attr("hidden"),
				Span(Class("delete-confirm-text"), gomponents.Text("Supprimer définitivement "+id+" ?")),
				Button(Type("submit"), Class("btn btn-danger btn-sm"), gomponents.Text("Confirmer")),
				Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("delete-cancel", "1"), gomponents.Text("Annuler")),
			),
		),
	)
}

// copyPreButton conservé : copie ciblée d'un bloc.
func copyPreButton(ariaLabel string) gomponents.Node {
	return Button(
		Type("button"),
		Class("btn btn-ghost btn-sm"),
		Data("copy-pre", "1"),
		gomponents.Attr("aria-label", ariaLabel),
		gomponents.Text("Copier"),
	)
}

// kbActions : barre d'actions secondaires (page détail).
func kbActions(k kb.KB, extras ...gomponents.Node) gomponents.Node {
	items := []gomponents.Node{
		secondaryAction("/kb/edit?id="+url.QueryEscape(k.ID), "Modifier"),
		copyLinkButton(k.ID),
	}
	items = append(items, extras...)
	items = append(items, deleteButton(k.ID))
	return Div(Class("kb-reader-actions"), gomponents.Group(items))
}

// copyLinkButton : copie du lien permanent de la fiche.
func copyLinkButton(id string) gomponents.Node {
	return Button(
		Type("button"),
		Class("btn btn-ghost btn-sm"),
		Data("copy-link", id),
		gomponents.Attr("aria-label", "Copier le lien de la KB"),
		gomponents.Text("Copier le lien"),
	)
}

// deleteButton : formulaire de suppression avec confirmation en ligne.
func deleteButton(id string) gomponents.Node {
	return Form(
		Action("/kb/delete"),
		Method("post"),
		Class("delete-form"),
		Input(Type("hidden"), Name("id"), Value(id)),
		Button(Type("submit"), Class("btn btn-ghost btn-sm danger-link"), Data("delete-trigger", "1"), gomponents.Text("Supprimer")),
		Span(Class("delete-confirm"), Data("delete-confirm", "1"), gomponents.Attr("hidden"),
			Span(Class("delete-confirm-text"), gomponents.Text("Supprimer définitivement "+id+" ?")),
			Button(Type("submit"), Class("btn btn-danger btn-sm"), gomponents.Text("Confirmer")),
			Button(Type("button"), Class("btn btn-secondary btn-sm"), Data("delete-cancel", "1"), gomponents.Text("Annuler")),
		),
	)
}

// secondaryAction est un bouton d'action secondaire.
func secondaryAction(href, label string) gomponents.Node {
	return A(Href(href), Class("btn btn-secondary btn-sm"), gomponents.Text(label))
}

// serviceNowURL construit l'URL de l'article ServiceNow d'une KB.
func serviceNowURL(id string) string {
	return "https://airbus.service-now.com/kb_view.do?sysparm_article=" + url.QueryEscape(id)
}

// serviceNowLink rend un lien externe (ServiceNow par défaut ou Lien externe).
func serviceNowLink(id, label, class string) gomponents.Node {
	return A(
		Href(serviceNowURL(id)),
		Target("_blank"),
		Rel("noopener noreferrer"),
		Class(class),
		gomponents.Text(label),
	)
}

// Note est conservé comme conteneur simple (compatibilité interne).
func Note(titre string, tags []string, sections ...gomponents.Node) gomponents.Node {
	var sousTitre []gomponents.Node
	if len(tags) > 0 {
		sousTitre = append(sousTitre, tagBadges(tags))
	}
	return Div(Class("detail-reader"),
		Div(Class("kb-reader"),
			Div(Class("kb-reader-head-simple"),
				H1(Class("kb-reader-title mono"), gomponents.Text(titre)),
				gomponents.Group(sousTitre),
			),
			gomponents.Group(sections),
		),
	)
}

// monoBody rend une trace brute en <pre> monospace échappé.
func monoBody(texte string) gomponents.Node {
	if strings.TrimSpace(texte) == "" {
		return I(Class("reader-empty-inline"), gomponents.Text("— vide —"))
	}
	return Pre(Class("kb-error-box mono"), gomponents.Text(texte))
}

// mdBody rend une section Markdown sûre (classe .md), vide → « — vide — ».
func mdBody(texte string, knownIDs []string) gomponents.Node {
	if strings.TrimSpace(texte) == "" {
		return I(Class("reader-empty-inline"), gomponents.Text("— vide —"))
	}
	return mdToNodeWithKnown(texte, knownIDs)
}

// noteSection : petit titre + corps.
func noteSection(titre string, body gomponents.Node) gomponents.Node {
	return Section(Class("reader-section"),
		H2(Class("reader-section-title"), gomponents.Text(titre)),
		body,
	)
}

// kbEntryWithBadge rend une KB dans une liste de connexions.
func kbEntry(k kb.KB) gomponents.Node {
	return kbEntryWithBadge(k, false)
}

func kbEntryWithBadge(k kb.KB, linked bool) gomponents.Node {
	var badge gomponents.Node
	if linked {
		badge = Span(Class("conn-badge"), gomponents.Attr("title", "Lien explicite [[…]]"), gomponents.Text("lien"))
	}
	return Li(Class("conn-item"),
		Span(Class("conn-meta"),
			A(Href("/kb/detail?id="+url.QueryEscape(k.ID)), Class("conn-link mono"), gomponents.Text(k.ID)),
			badge,
		),
		Span(Class("conn-excerpt"), gomponents.Text(firstLine(k.Erreur))),
	)
}
