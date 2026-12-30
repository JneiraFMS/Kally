package pages

import (
	"strconv"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// helpAssetVersion est ajouté en query string aux captures de l'aide
// (?v=N) : le handler les sert avec un cache immuable, donc toute recapture
// doit incrémenter cette version pour forcer le rechargement navigateur.
const helpAssetVersion = "1"

// helpUpdatedLabel : date de dernière mise à jour des captures et du contenu.
const helpUpdatedLabel = "décembre 2026"

// helpShot décrit une capture affichée dans l'aide : nom du fichier WebP
// embarqué (sans extension), texte alternatif, légende et dimensions réelles.
type helpShot struct {
	Name    string
	Alt     string
	Caption string
	Width   int
	Height  int
}

// helpShots centralise les métadonnées des captures. Toute capture
// référencée ici doit exister dans web/assets/help/<Name>.webp et dans les
// dimensions annoncées (vérifié par les tests).
var helpShots = map[string]helpShot{
	"accueil-split": {
		Name: "accueil-split", Width: 1200, Height: 750,
		Alt:     "Accueil Nodus en vue Côte à côte : barre latérale de navigation, liste des fiches à gauche et lecteur de la fiche sélectionnée à droite.",
		Caption: "La vue Côte à côte : la liste des fiches à gauche, le lecteur de la fiche sélectionnée à droite.",
	},
	"accueil-grille": {
		Name: "accueil-grille", Width: 1200, Height: 750,
		Alt:     "Accueil Nodus en vue Grille : cartes des fiches KB avec identifiant, module, date, titre, tag et T-code.",
		Caption: "La vue Grille : une carte par fiche, métadonnées en texte nu (ID · module · date, titre, tag, T-code).",
	},
	"accueil-tableau": {
		Name: "accueil-tableau", Width: 1200, Height: 750,
		Alt:     "Accueil Nodus en vue Tableau : lignes denses avec colonnes ID, Module, Titre, Tag, T-codes et Date.",
		Caption: "La vue Tableau : une ligne par fiche, colonnes triables et défilement horizontal interne si nécessaire.",
	},
	"fiche-detail": {
		Name: "fiche-detail", Width: 1200, Height: 833,
		Alt:     "Fiche KB en pleine page : barre d'actions, métadonnées, symptôme en encadré rouge, notes, résolution et connexions.",
		Caption: "La fiche détail : actions en tête, symptôme brut, notes et résolution rendues en Markdown, puis connexions et contexte.",
	},
	"editeur": {
		Name: "editeur", Width: 1200, Height: 792,
		Alt:     "Éditeur unifié en mode Incident SAP, onglet Édition : bascules Incident SAP et Note libre, champs Identifiant, Module, T-codes, Message d'erreur, Tags, Notes et Résolution.",
		Caption: "L'éditeur unifié : bascule Incident SAP / Note libre, onglets Édition / Aperçu et champs Markdown avec collage d'images.",
	},
	"graphe": {
		Name: "graphe", Width: 1200, Height: 750,
		Alt:     "Graphe global : nœuds KB, tags en losange et T-codes en carré reliés par des arêtes, avec le panneau d'inspection à droite.",
		Caption: "Le graphe global : fiches, tags (losanges), T-codes (carrés) et liens wiki en pointillés ; le panneau d'inspection détaille le nœud sélectionné.",
	},
	"journal": {
		Name: "journal", Width: 1200, Height: 833,
		Alt:     "Page Journal : composeur du jour avec type segmenté Note, Résolu, À suivre, sélecteur de KB et timeline groupée par date.",
		Caption: "Le journal : composeur du jour (type, KB liée, contenu Markdown) et timeline groupée par date.",
	},
	"recherche": {
		Name: "recherche", Width: 1200, Height: 750,
		Alt:     "Recherche avancée dans les KB : formulaire terme et tag, compteur de résultats et extraits avec termes surlignés.",
		Caption: "La recherche avancée des KB : tous les termes sont requis, le tag s'ajoute en filtre et l'extrait montre la section la plus pertinente.",
	},
	"palette": {
		Name: "palette", Width: 1200, Height: 750,
		Alt:     "Palette de commandes Nodus ouverte : champ de recherche, liste des actions et fiches numérotées par type, rappel des touches de navigation.",
		Caption: "La palette de commandes (⌘K / Ctrl+K / /) : actions, vues, fiches et « Copier la réponse » pour les fiches résolues.",
	},
	"aide-memoire": {
		Name: "aide-memoire", Width: 1200, Height: 750,
		Alt:     "Aide-mémoire SAP : onglets de catégories, recherche instantanée et tableaux de transactions, tables et champs copiables.",
		Caption: "L'aide-mémoire SAP : catégories en onglets, recherche instantanée et codes cliquables pour copier une transaction, une table ou un champ.",
	},
}

// helpSectionDef décrit une section de l'aide : identifiant d'ancre, titre
// du sommaire et contenu.
type helpSectionDef struct {
	ID    string
	Title string
	Body  []gomponents.Node
}

// PageHelp rend la page d'aide utilisateur : sommaire ancré + sections
// illustrées par des captures embarquées (thème sombre Polar Night).
func PageHelp(currentPath string) gomponents.Node {
	sections := helpSections()
	tocItems := make([]gomponents.Node, 0, len(sections))
	sectionNodes := make([]gomponents.Node, 0, len(sections))
	for _, s := range sections {
		tocItems = append(tocItems, Li(
			A(Href("#"+s.ID), Class("help-toc-link"), gomponents.Text(s.Title)),
		))
		sectionNodes = append(sectionNodes, Section(
			ID(s.ID),
			Class("help-section"),
			gomponents.Attr("aria-labelledby", s.ID+"-title"),
			H2(ID(s.ID+"-title"), gomponents.Text(s.Title)),
			gomponents.Group(s.Body),
		))
	}

	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Aide")),
				P(Class("page-sub"), gomponents.Text("Guide d'utilisation de Nodus : fiches KB, graphe, journal, recherches et raccourcis.")),
				P(Class("help-updated"), gomponents.Text("Contenu et captures mis à jour en "+helpUpdatedLabel+" · captures en thème sombre Polar Night.")),
			),
		),
		Div(Class("help-layout"),
			Nav(
				ID("help-toc"),
				Class("help-toc"),
				gomponents.Attr("aria-label", "Sommaire de l'aide"),
				P(Class("help-toc-title"), gomponents.Text("Sommaire")),
				Ul(Class("help-toc-list"), gomponents.Group(tocItems)),
			),
			Article(Class("help-article"), gomponents.Group(sectionNodes)),
		),
	}
	return layout("Aide", currentPath, content)
}

// helpParagraph rend un paragraphe de texte simple.
func helpParagraph(text string) gomponents.Node {
	return P(gomponents.Text(text))
}

// helpList rend une liste à puces.
func helpList(items ...string) gomponents.Node {
	nodes := make([]gomponents.Node, 0, len(items))
	for _, item := range items {
		nodes = append(nodes, Li(gomponents.Text(item)))
	}
	return Ul(Class("help-list"), gomponents.Group(nodes))
}

// helpNote rend un encadré de remarque.
func helpNote(text string) gomponents.Node {
	return Div(Class("help-note"), gomponents.Text(text))
}

// helpKey rend une touche clavier décorative (le libellé reste du texte).
func helpKey(label string) gomponents.Node {
	return gomponents.El("kbd", Class("kbd"), gomponents.Text(label))
}

// helpKeys rend un tableau descriptif de raccourcis (touches → action).
func helpKeys(entries ...[2]string) gomponents.Node {
	nodes := make([]gomponents.Node, 0, len(entries)*2)
	for _, entry := range entries {
		nodes = append(nodes, Dt(helpKey(entry[0])))
		nodes = append(nodes, Dd(gomponents.Text(entry[1])))
	}
	return Dl(Class("help-keys"), gomponents.Group(nodes))
}

// helpFigure rend une capture légendée. Une clé inconnue ne rend rien : les
// tests garantissent que chaque figure référence une capture déclarée.
func helpFigure(name string) gomponents.Node {
	shot, ok := helpShots[name]
	if !ok {
		return gomponents.Group(nil)
	}
	src := "/assets/help/" + shot.Name + ".webp?v=" + helpAssetVersion
	return Figure(Class("help-figure"),
		Img(
			Class("help-shot"),
			Src(src),
			Alt(shot.Alt),
			gomponents.Attr("width", strconv.Itoa(shot.Width)),
			gomponents.Attr("height", strconv.Itoa(shot.Height)),
			gomponents.Attr("loading", "lazy"),
			gomponents.Attr("decoding", "async"),
		),
		FigCaption(Class("help-caption"), gomponents.Text(shot.Caption)),
	)
}

// helpSections : contenu éditorial de l'aide, dans l'ordre du sommaire.
func helpSections() []helpSectionDef {
	return []helpSectionDef{
		{
			ID:    "prise-en-main",
			Title: "Prise en main",
			Body: []gomponents.Node{
				helpParagraph("Nodus s'organise autour d'une barre latérale : Fiches KB (accueil), Graphe, Journal, Aide-mémoire SAP et Aide, puis les raccourcis de tags. La barre supérieure affiche le fil d'Ariane, la recherche et le bouton « Nouvelle fiche ». Le pied de la barre latérale donne accès au dossier local et à la bascule de thème (Polar Night sombre, Snow Storm clair)."),
				helpFigure("accueil-split"),
				helpParagraph("La palette de commandes s'ouvre avec ⌘K sur macOS, Ctrl+K ailleurs, ou la touche / hors champ de saisie. Elle rassemble les actions (créer une fiche, ouvrir le graphe, le journal ou l'aide-mémoire, changer de vue, basculer le thème) et les fiches de la base. Tapez pour filtrer, déplacez-vous avec ↑ et ↓, validez avec Entrée, fermez avec Échap. Pour une fiche dont la résolution est renseignée, la palette propose aussi « Copier la réponse »."),
				helpNote("La touche ? ouvre cette page d'aide depuis n'importe quel écran, hors champ de saisie."),
			},
		},
		{
			ID:    "fiches",
			Title: "Parcourir les fiches KB",
			Body: []gomponents.Node{
				helpParagraph("L'accueil propose trois présentations de la même base, via la bascule segmentée : Côte à côte (liste et lecteur, par défaut), Grille (cartes) et Tableau (une ligne dense par fiche, colonnes triables). Le choix est mémorisé dans le navigateur. Sur mobile, ou en Grille et Tableau, un clic ouvre la fiche dans un tiroir latéral."),
				helpFigure("accueil-grille"),
				helpFigure("accueil-tableau"),
				helpList(
					"La recherche instantanée filtre les fiches à la frappe sur l'ID, le titre, les tags et les T-codes.",
					"Le contrôle d'état Toutes / Complètes / À compléter s'appuie sur la complétude : une fiche est complète quand Erreur, Notes et Résolution sont renseignées.",
					"Le sélecteur de tri réordonne la liste (date, ID, module, titre…).",
					"Les tags de la barre latérale appliquent un filtre serveur ; plusieurs tags s'additionnent (ET). « Sans tag » n'affiche que les fiches sans tag.",
					"« Recherche avancée » ouvre la recherche plein texte ; « Réinitialiser » efface le filtre de tag et la recherche.",
				),
			},
		},
		{
			ID:    "fiche-detail",
			Title: "Lire une fiche",
			Body: []gomponents.Node{
				helpParagraph("Le lecteur, qu'il soit affiché en pleine page, dans le volet Côte à côte ou dans le tiroir, rassemble tout le contexte d'une fiche :"),
				helpList(
					"Barre d'actions : lien externe (ou ServiceNow), copie du wikilink [[ID]], ouverture dans le graphe et Modifier.",
					"Métadonnées en ligne : statut, module, tags, T-codes copiables d'un clic et date de dernière modification.",
					"Sections adaptatives : seules les sections non vides s'affichent. Le symptôme est une trace brute en police mono avec « Copier le message ». Notes et Résolution sont rendues en Markdown ; « Copier la réponse » copie la résolution.",
					"Connexions et contexte : liens sortants [[…]], références entrantes (rétroliens), mentions du journal et KB liées.",
					"Si une autre fiche commence par le même symptôme, un bandeau signale le doublon.",
					"La suppression se trouve en pied de fiche, protégée par une confirmation intégrée.",
				),
				helpFigure("fiche-detail"),
			},
		},
		{
			ID:    "creer-editer",
			Title: "Créer et modifier",
			Body: []gomponents.Node{
				helpParagraph("« Nouvelle fiche » ouvre l'éditeur unifié. La bascule Incident SAP / Note libre adapte les champs : l'incident utilise un message d'erreur et une résolution, la note libre un titre et une seule note. Les champs du mode masqué sont désactivés et ne sont pas envoyés."),
				helpList(
					"Onglets Édition / Aperçu : l'aperçu affiche l'erreur en texte brut (jamais interprétée en Markdown) et rend Notes et Résolution avec le même moteur que la fiche.",
					"Collez ou glissez des images dans Notes, Résolution ou le contenu du journal : elles sont envoyées au serveur puis insérées sous la forme ![image](/media/<hash>.<ext>). Formats acceptés : PNG, JPEG, GIF et WebP, 5 Mo maximum ; le SVG est refusé.",
					"Les métadonnées optionnelles (Module, T-codes, Lien externe) alimentent les cartes, le tableau et le graphe.",
					"Les erreurs de validation s'affichent sous le champ concerné.",
				),
				helpFigure("editeur"),
				helpNote("À la création uniquement, la case d'enregistrement local écrit aussi un fichier .md dans votre dossier local, en plus de l'enregistrement habituel (voir « Bibliothèque locale »)."),
			},
		},
		{
			ID:    "liens-graphe",
			Title: "Liens wiki et graphe",
			Body: []gomponents.Node{
				helpParagraph("Dans Notes et Résolution, un wikilink [[ID]] pointe vers une autre fiche. La cible doit être un identifiant de KB valide ; les liens placés dans un bloc de code, du code inline ou échappés par \\[[ ne sont pas interprétés."),
				helpList(
					"Un lien vers une fiche existante ouvre cette fiche. Vers un identifiant inconnu, il s'affiche comme lien mort et ouvre le formulaire de création prérempli.",
					"Les rétroliens sont orientés : si A cite B, la fiche B liste A parmi ses références liées.",
					"Les KB liées regroupent les fiches qui partagent un tag ou qu'un wikilink sortant cible.",
					"Le journal accepte aussi les wikilinks ; ses mentions remontent dans « Journal lié » sur la fiche.",
				),
				helpParagraph("Le graphe global dessine les fiches, les tags (losanges), les T-codes (carrés) et les liens [[…]] en pointillés. Activez ou masquez les couches Tags, T-codes et Liens, cherchez un nœud, zoomez à la molette ou avec les boutons, et cliquez pour surligner ses voisins. Double-cliquez une fiche pour l'ouvrir, un tag pour filtrer l'accueil, un T-code pour lancer la recherche. Le panneau d'inspection détaille le nœud sélectionné."),
				helpFigure("graphe"),
			},
		},
		{
			ID:    "journal",
			Title: "Le journal",
			Body: []gomponents.Node{
				helpParagraph("Le journal est daté : chaque jour (AAAA-MM-JJ) contient une ou plusieurs entrées avec une heure, un type (Note, Résolu, À suivre), une KB liée facultative et un contenu Markdown où les images sont collables. Un jour réduit à une simple note sans métadonnée reste un fichier Markdown brut, jamais réécrit."),
				helpList(
					"Sur la page Journal, le composeur ajoute une entrée du jour : le type est un contrôle segmenté et le sélecteur de KB accepte plusieurs fiches. La première devient la KB liée ; les suivantes sont ajoutées en wikilinks [[ID]] dans le contenu.",
					"La timeline est groupée par date en français. Chaque jour peut être modifié ou supprimé avec une confirmation intégrée.",
					"Le filtre instantané cherche dans les dates, heures, types, KB et contenus. « Recherche avancée » ouvre la recherche plein texte du journal, avec filtres type et KB, extraits centrés et termes surlignés.",
					"Les rétroliens du journal apparaissent dans « Journal lié » sur chaque fiche KB concernée.",
				),
				helpFigure("journal"),
			},
		},
		{
			ID:    "recherches",
			Title: "Rechercher",
			Body: []gomponents.Node{
				helpParagraph("Trois recherches complémentaires sont disponibles :"),
				helpList(
					"La recherche instantanée (accueil et journal) filtre à la frappe, sans tenir compte de la casse, et accepte les caractères dans l'ordre (fuzzy).",
					"La recherche avancée des KB (/kb/search) cherche en plein texte dans l'ID, les tags, l'erreur, les notes et la résolution. Tous les termes sont requis, sans tenir compte de la casse ni des accents. Un filtre de tag peut s'ajouter ; chaque résultat affiche un extrait de la section la plus pertinente avec les termes surlignés.",
					"La recherche du journal (/journal/search) applique le même principe au contenu et aux métadonnées des entrées, avec des filtres par type et par KB.",
				),
				helpParagraph("La palette de commandes cherche également dans les fiches et propose « Copier la réponse » pour les fiches résolues."),
				helpFigure("recherche"),
				helpFigure("palette"),
			},
		},
		{
			ID:    "aide-memoire",
			Title: "Aide-mémoire SAP",
			Body: []gomponents.Node{
				helpParagraph("L'Aide-mémoire SAP est construit à partir des notes de la fiche SAP-CHEAT-SHEET. Ses sections ## N. et leurs tableaux Markdown sont classés en cinq catégories : Transactions essentielles, Achats PR/PO, Fournisseurs & Stocks, IDocs & Interfaces, Jointures & Cas pratiques."),
				helpList(
					"Les onglets changent de catégorie ; la recherche instantanée filtre les lignes de toutes les catégories et affiche le nombre de résultats.",
					"Un clic sur un code (transaction, table ou champ) le copie dans le presse-papiers.",
					"Sans fiche source, la page affiche un état vide explicite.",
				),
				helpFigure("aide-memoire"),
			},
		},
		{
			ID:    "bibliotheque-locale",
			Title: "Bibliothèque locale",
			Body: []gomponents.Node{
				helpParagraph("Dans les navigateurs qui prennent en charge l'API File System Access (Chrome et Edge), le bouton « Dossier local » de la barre latérale permet de choisir un dossier de votre ordinateur. Les fichiers <ID>.md qu'il contient sont lus localement et affichés avec les fiches partagées, sans jamais être envoyés au serveur."),
				helpList(
					"Chaque session demande une reconnexion explicite d'un clic sur « Dossier local » ; le dossier choisi reste mémorisé dans le navigateur.",
					"Les fiches locales se consultent dans le même lecteur et le même tiroir, avec Modifier et Supprimer (le fichier local). Elles n'apparaissent ni dans le graphe, ni dans les rétroliens, ni dans les listes du serveur.",
					"À la création, cochez « Enregistrer dans mon dossier local » pour écrire la fiche en .md sur votre poste en plus de l'enregistrement habituel.",
					"Limites : les images collées restent servies par le serveur ; sans JavaScript ou sur Firefox et Safari, la barre locale reste masquée et l'application est inchangée.",
				),
				helpNote("Un filtre de tag ou une recherche serveur actifs suspendent l'affichage des fiches locales."),
			},
		},
		{
			ID:    "raccourcis",
			Title: "Raccourcis clavier",
			Body: []gomponents.Node{
				helpKeys(
					[2]string{"⌘K / Ctrl+K", "Ouvrir ou fermer la palette de commandes"},
					[2]string{"/", "Ouvrir la palette (hors champ de saisie)"},
					[2]string{"?", "Ouvrir cette page d'aide (hors champ de saisie)"},
					[2]string{"↑ / ↓", "Parcourir les résultats de la palette"},
					[2]string{"Entrée", "Ouvrir le résultat sélectionné"},
					[2]string{"Échap", "Fermer la palette, le tiroir ou la barre latérale mobile"},
				),
				helpParagraph("Le thème se bascule depuis la barre latérale, ou depuis l'icône de la barre supérieure sur mobile. Le choix est mémorisé et appliqué avant le premier rendu, sans flash."),
			},
		},
	}
}
