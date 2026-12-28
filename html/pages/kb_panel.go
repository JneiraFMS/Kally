package pages

import (
	"grz/internal/application/dto"
	kb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// PageKBDetailPanel est le FRAGMENT servi par GET /kb/panel et injecté par
// le script du tiroir (grz-drawer) dans #kb-drawer-body : aucun layout,
// aucune navbar, aucune feuille — le shell du tiroir fournit la structure
// de page et les scripts (les <script> injectés via innerHTML ne sont pas
// exécutés, le comportement vit donc dans le layout / le shell).
//
// Le contenu réutilise exactement les builders de la page détail
// (detailSections : Erreur/Symptôme, Notes & cause racine, Résolution,
// Fiches liées, KB liées) : fiche adaptative — seules les sections non
// vides se rendent. Le fragment porte data-kb-id / data-kb-module pour que
// le shell du tiroir mette à jour son en-tête fixe.
func PageKBDetailPanel(detail dto.KBDetail) gomponents.Node {
	k := detail.KB

	return Div(
		ID("kb-panel"),
		Data("kb-id", k.ID),
		Data("kb-module", moduleSAP(k.Tags)),
		Class("px-6 py-5 space-y-5"),
		panelHeader(k),
		// Barre d'actions du tiroir : Modifier, Copier le lien et
		// Supprimer avec confirmation en ligne — la fiche reste éditable
		// sans quitter le tiroir.
		kbActions(k),
		gomponents.Group(detailSections(detail)),
	)
}

// panelHeader : bandeau du fragment — identifiant mono (lien ServiceNow),
// module dérivé, date tabular-nums, bandeau T-codes cliquables (notation
// /n). Sans bordure épaisse : le sous-titre vit en texte nu.
func panelHeader(k kb.KB) gomponents.Node {
	var meta []gomponents.Node
	meta = append(meta,
		H2(Class("font-mono text-lg font-semibold text-g-hi"),
			serviceNowLink(k.ID, k.ID, "hover:underline")),
	)
	if module := moduleSAP(k.Tags); module != "" {
		meta = append(meta,
			Span(Class("text-g-text"), gomponents.Text("·")),
			Span(Class("text-xs text-g-text"), gomponents.Text(module)),
		)
	}

	var dated []gomponents.Node
	if !k.Modified.IsZero() {
		dated = append(dated,
			Span(Class("tabular-nums font-mono text-[11px] text-g-text"),
				gomponents.Text(k.Modified.Format("2006-01-02"))),
		)
	}

	return Div(Class("space-y-2"),
		Div(Class("flex items-start justify-between gap-3 flex-wrap"),
			Div(Class("flex items-baseline gap-2 flex-wrap"), gomponents.Group(meta)),
			gomponents.Group(dated),
		),
		tcodeBanner(k),
	)
}

// tcodeBanner : boutons mono des T-codes dérivés (notation /n, prêts pour
// la barre de commande SAP) : un clic copie /n<CODE> et affiche « Copié »
// (script global uiActionsScript, délégué sur [data-tcode]).
func tcodeBanner(k kb.KB) gomponents.Node {
	codes := kBTcodes(k)
	if len(codes) == 0 {
		return nil
	}
	var chips []gomponents.Node
	for _, code := range codes {
		chips = append(chips, Button(
			Type("button"),
			Class("tcode-chip"),
			Data("tcode", code),
			gomponents.Attr("aria-label", "Copier la commande SAP /n"+code),
			Span(Class("tcode-chip-label"), gomponents.Text("/n"+code)),
		))
	}
	return Div(Class("flex flex-wrap items-center gap-1.5"), gomponents.Group(chips))
}
