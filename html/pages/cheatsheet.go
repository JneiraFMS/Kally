package pages

import (
	"regexp"
	"strconv"
	"strings"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// CheatCategory regroupe les sections de l'aide-mémoire SAP par thème.
type CheatCategory struct {
	ID       string
	Title    string
	Sections []CheatSection
}

// CheatSection correspond à un titre `## N. …` du contenu SAP-CHEAT-SHEET.
type CheatSection struct {
	Title  string
	Blocks []CheatBlock
}

// CheatBlock est un tableau markdown précédé éventuellement d'une légende.
type CheatBlock struct {
	Caption string
	Headers []string
	Rows    [][]string
}

// cheatCategories : découpage éditorial des sections numérotées 1..12 du
// contenu de SAP-CHEAT-SHEET en cinq catégories de la vue Aide-mémoire.
var cheatCategories = []struct {
	ID    string
	Title string
}{
	{"essentielles", "Transactions essentielles"},
	{"achats", "Achats PR/PO"},
	{"fournisseurs", "Fournisseurs & Stocks"},
	{"idocs", "IDocs & Interfaces"},
	{"jointures", "Jointures & Cas pratiques"},
}

// cheatCategoryFor classe une section selon son numéro initial (1..12).
func cheatCategoryFor(sectionTitle string) int {
	trimmed := strings.TrimSpace(sectionTitle)
	digits := 0
	for digits < len(trimmed) && trimmed[digits] >= '0' && trimmed[digits] <= '9' {
		digits++
	}
	if digits > 0 {
		if num, err := strconv.Atoi(trimmed[:digits]); err == nil {
			switch {
			case num == 1:
				return 0
			case num == 2 || num == 3:
				return 1
			case num >= 4 && num <= 6:
				return 2
			case num == 7:
				return 3
			case num >= 8:
				return 4
			}
		}
	}
	lower := strings.ToLower(trimmed)
	switch {
	case strings.Contains(lower, "transaction") && strings.Contains(lower, "essentielle"):
		return 0
	case strings.Contains(lower, "pr") || strings.Contains(lower, "po"):
		return 1
	case strings.Contains(lower, "fournisseur") || strings.Contains(lower, "article") || strings.Contains(lower, "stock") || strings.Contains(lower, "réception"):
		return 2
	case strings.Contains(lower, "idoc"):
		return 3
	default:
		return 4
	}
}

// ParseCheatSheet analyse les notes markdown de SAP-CHEAT-SHEET (titres
// `## …` et tableaux pipes) et retourne les cinq catégories de la vue.
// Les cellules sont réduites en texte brut (backticks, gras, wikilinks).
func ParseCheatSheet(notes string) []CheatCategory {
	categories := make([]CheatCategory, len(cheatCategories))
	for i, cat := range cheatCategories {
		categories[i] = CheatCategory{ID: cat.ID, Title: cat.Title}
	}
	var section *CheatSection
	var caption string
	var tableLines []string

	flushTable := func() {
		if section == nil || len(tableLines) == 0 {
			tableLines = nil
			return
		}
		block, ok := parseCheatTable(tableLines, caption)
		tableLines = nil
		caption = ""
		if ok {
			section.Blocks = append(section.Blocks, block)
		}
	}
	flushSection := func() {
		flushTable()
		if section != nil && len(section.Blocks) > 0 {
			cat := cheatCategoryFor(section.Title)
			categories[cat].Sections = append(categories[cat].Sections, *section)
		}
		section = nil
		caption = ""
	}

	for _, raw := range strings.Split(notes, "\n") {
		line := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw), "\\"))
		switch {
		case strings.HasPrefix(line, "## "):
			flushSection()
			section = &CheatSection{Title: strings.TrimSpace(strings.TrimPrefix(line, "## "))}
		case strings.HasPrefix(line, "|"):
			if section != nil {
				tableLines = append(tableLines, line)
			}
		case line == "":
			flushTable()
		default:
			flushTable()
			if section != nil {
				caption = cleanCheatInline(line)
			}
		}
	}
	flushSection()

	// Ne garde que les catégories qui ont de la matière.
	out := make([]CheatCategory, 0, len(categories))
	for _, cat := range categories {
		if len(cat.Sections) > 0 {
			out = append(out, cat)
		}
	}
	return out
}

// parseCheatTable convertit un tableau markdown pipes en CheatBlock.
func parseCheatTable(lines []string, caption string) (CheatBlock, bool) {
	if len(lines) < 2 {
		return CheatBlock{}, false
	}
	headers := splitCheatRow(lines[0])
	if len(headers) == 0 {
		return CheatBlock{}, false
	}
	block := CheatBlock{Caption: caption, Headers: headers}
	for i := 1; i < len(lines); i++ {
		cells := splitCheatRow(lines[i])
		if len(cells) == 0 || isCheatSeparator(cells) {
			continue
		}
		for len(cells) < len(headers) {
			cells = append(cells, "")
		}
		block.Rows = append(block.Rows, cells[:len(headers)])
	}
	return block, len(block.Rows) > 0
}

func splitCheatRow(line string) []string {
	trimmed := strings.TrimSpace(line)
	trimmed = strings.TrimPrefix(trimmed, "|")
	trimmed = strings.TrimSuffix(trimmed, "|")
	parts := strings.Split(trimmed, "|")
	cells := make([]string, 0, len(parts))
	for _, part := range parts {
		cells = append(cells, cleanCheatInline(part))
	}
	return cells
}

func isCheatSeparator(cells []string) bool {
	for _, cell := range cells {
		if strings.Trim(cell, "-: ") != "" {
			return false
		}
	}
	return true
}

var (
	cheatWikilink = regexp.MustCompile(`\[\[([^\]|]+)(?:\|[^\]]*)?\]\]`)
	cheatLink     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
)

// cleanCheatInline réduit une cellule markdown en texte lisible.
func cleanCheatInline(cell string) string {
	s := strings.TrimSpace(cell)
	s = cheatWikilink.ReplaceAllString(s, "$1")
	s = cheatLink.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.TrimSpace(s)
	return s
}

// cheatCodePattern reconnaît un code de transaction, une table ou un champ
// SAP copiable (majuscules/chiffres/underscore, au moins 2 caractères).
var cheatCodePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{1,}$`)

// PageCheatSheet rend la vue Aide-mémoire SAP à partir du contenu de la KB
// SAP-CHEAT-SHEET (catégories, tableaux, recherche instantanée et copie des
// codes). Sans KB source, un état vide explicite est affiché.
func PageCheatSheet(currentPath string, notes string, found bool) gomponents.Node {
	categories := ParseCheatSheet("")
	if found {
		categories = ParseCheatSheet(notes)
	}

	content := []gomponents.Node{
		Div(Class("page-head"),
			Div(Class("page-head-text"),
				H1(gomponents.Text("Aide-mémoire SAP")),
				P(Class("page-sub"), gomponents.Text("Transactions, tables et champs essentiels pour naviguer dans SAP/ERP.")),
			),
		),
	}

	if len(categories) == 0 {
		content = append(content,
			Div(Class("empty-state"),
				P(Class("empty-title"), gomponents.Text("Aucun aide-mémoire disponible.")),
				P(Class("empty-desc"), gomponents.Text("La fiche SAP-CHEAT-SHEET est introuvable ou ne contient aucun tableau.")),
				A(Href("/kb/new"), Class("btn btn-primary"), gomponents.Text("Créer une fiche")),
			),
		)
		return layout("Aide-mémoire SAP", currentPath, content)
	}

	tabs := make([]gomponents.Node, 0, len(categories))
	panels := make([]gomponents.Node, 0, len(categories))
	totalRows := 0
	for i, cat := range categories {
		pressed := "false"
		if i == 0 {
			pressed = "true"
		}
		tabs = append(tabs, Button(
			Type("button"),
			Class("seg-btn"),
			Role("tab"),
			Data("cheat-tab", cat.ID),
			gomponents.Attr("aria-pressed", pressed),
			gomponents.Attr("aria-selected", pressed),
			gomponents.Text(cat.Title),
		))
		var sections []gomponents.Node
		catRows := 0
		for _, section := range cat.Sections {
			var blocks []gomponents.Node
			for _, block := range section.Blocks {
				catRows += len(block.Rows)
				blocks = append(blocks, cheatTable(block))
			}
			sections = append(sections, Div(Class("cheat-section"),
				H2(Class("cheat-section-title"), gomponents.Text(section.Title)),
				gomponents.Group(blocks),
			))
		}
		totalRows += catRows
		hidden := ""
		if i > 0 {
			hidden = " hidden"
		}
		panels = append(panels, Div(
			Class("cheat-panel"+hidden),
			Role("tabpanel"),
			Data("cheat-panel", cat.ID),
			gomponents.Group(sections),
			P(Class("cheat-empty"), gomponents.Attr("hidden"), gomponents.Text("Aucune ligne ne correspond à cette recherche.")),
		))
	}

	content = append(content,
		Div(Class("cheat-toolbar"),
			Div(Class("search-box cheat-search-box"),
				searchIconSVG(),
				Input(
					ID("cheat-search"),
					Type("search"),
					AutoComplete("off"),
					Placeholder("Rechercher une transaction, une table, un champ…"),
					gomponents.Attr("aria-label", "Rechercher dans l'aide-mémoire"),
					Data("cheat-search", "1"),
				),
				Span(ID("cheat-count"), Class("search-count tabular"), gomponents.Attr("role", "status"), gomponents.Text(strconv.Itoa(totalRows)+" lignes")),
			),
		),
		Div(Class("seg cheat-tabs"), Role("tablist"), gomponents.Attr("aria-label", "Catégories de l'aide-mémoire"), gomponents.Group(tabs)),
		Div(Class("cheat-panels"), gomponents.Group(panels)),
	)

	return layout("Aide-mémoire SAP", currentPath, content)
}

func cheatTable(block CheatBlock) gomponents.Node {
	headCells := make([]gomponents.Node, 0, len(block.Headers))
	for _, h := range block.Headers {
		headCells = append(headCells, Th(gomponents.Attr("scope", "col"), gomponents.Text(h)))
	}
	rows := make([]gomponents.Node, 0, len(block.Rows))
	for _, row := range block.Rows {
		cells := make([]gomponents.Node, 0, len(row))
		for i, cell := range row {
			if i == 0 {
				cells = append(cells, Td(Class("cheat-code-cell"), cheatCodeCell(cell)))
				continue
			}
			cells = append(cells, Td(gomponents.Text(cell)))
		}
		rows = append(rows, Tr(gomponents.Group(cells)))
	}
	var caption gomponents.Node
	if block.Caption != "" {
		caption = P(Class("cheat-caption"), gomponents.Text(block.Caption))
	}
	return Div(Class("cheat-block"),
		caption,
		Div(Class("table-wrap"),
			Table(Class("cheat-table"),
				THead(Tr(gomponents.Group(headCells))),
				TBody(gomponents.Group(rows)),
			),
		),
	)
}

// cheatCodeCell rend la première cellule : chaque code SAP copiable devient
// un bouton (data-copy-code, câblé par app.js) ; le reste du texte demeure
// statique.
func cheatCodeCell(cell string) gomponents.Node {
	tokens := strings.Fields(cell)
	if len(tokens) == 0 {
		return gomponents.Text("")
	}
	nodes := make([]gomponents.Node, 0, len(tokens)*2)
	for i, token := range tokens {
		code := strings.Trim(token, ",;()")
		if cheatCodePattern.MatchString(code) {
			nodes = append(nodes, Button(
				Type("button"),
				Class("cheat-code"),
				Data("copy-code", code),
				Title("Copier "+code),
				gomponents.Text(code),
			))
		} else {
			nodes = append(nodes, Span(gomponents.Text(token)))
		}
		if i < len(tokens)-1 {
			nodes = append(nodes, gomponents.Text(" "))
		}
	}
	return gomponents.Group(nodes)
}
