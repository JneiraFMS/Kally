package pages

import (
	"regexp"
	"strings"
)

// CardPreview décrit le titre et l'extrait texte brut d'une KB, partagés
// par les cartes serveur, la vue tableau, la recherche et le parse local
// (POST /kb/local/parse) pour que le clone JS ne dérive rien lui-même.
type CardPreview struct {
	Title    string
	Excerpt  string
	Fallback bool
}

var (
	mdImagePattern    = regexp.MustCompile(`!\[([^\]]*)\]\([^)]*\)`)
	mdLinkPattern     = regexp.MustCompile(`\[([^\]]+)\]\([^)]*\)`)
	mdWikilinkPattern = regexp.MustCompile(`\[\[([^\]|]+)(?:\|[^\]]*)?\]\]`)
)

// PlainCardPreview dérive le titre et l'extrait texte brut d'une carte KB.
// L'Erreur est une trace brute : elle n'est jamais nettoyée (les « *** »
// sont significatifs). Sans Erreur, le repli Notes (markdown) est nettoyé et
// Fallback vaut true.
func PlainCardPreview(erreur, notes string) CardPreview {
	if title := firstLine(erreur); title != "" {
		return CardPreview{
			Title:    title,
			Excerpt:  excerpt(afterFirstLine(erreur), 140),
			Fallback: false,
		}
	}
	title, excerptLine := plainMarkdownPreview(notes)
	if title == "" {
		return CardPreview{Title: "Sans titre renseigné", Fallback: true}
	}
	return CardPreview{
		Title:    title,
		Excerpt:  excerpt(excerptLine, 140),
		Fallback: true,
	}
}

// plainMarkdownPreview retourne la première ligne nettoyée du markdown comme
// titre et la suivante comme extrait (lignes vides et séparateurs ignorés).
func plainMarkdownPreview(notes string) (title, excerpt string) {
	for _, line := range strings.Split(notes, "\n") {
		cleaned := plainMarkdownLine(line)
		if cleaned == "" {
			continue
		}
		if title == "" {
			title = cleaned
			continue
		}
		return title, cleaned
	}
	return title, ""
}

// plainMarkdownLine réduit une ligne markdown à son texte lisible : marqueurs
// de bloc retirés (citation, heading, puce/numéro), tableaux joints par
// « · », puis marqueurs inline retirés.
func plainMarkdownLine(line string) string {
	s := strings.TrimSpace(line)
	if s == "" {
		return ""
	}
	if cells, isTable := markdownTableCells(s); isTable {
		return cells
	}
	for strings.HasPrefix(s, ">") {
		s = strings.TrimSpace(strings.TrimPrefix(s, ">"))
	}
	if s == "" {
		return ""
	}
	// Un heading garde son contenu tel quel : « ## 1. Transactions » donne
	// « 1. Transactions », la numérotation interne n'est pas une liste.
	if rest, ok := trimMarkdownHeading(s); ok {
		return cleanInlineMarkdown(rest)
	}
	if rest, ok := trimMarkdownListMarker(s); ok {
		s = rest
	}
	return cleanInlineMarkdown(s)
}

// markdownTableCells détecte une ligne de tableau markdown et retourne ses
// cellules nettoyées jointes par « · ». Une ligne séparatrice (|---|---|)
// ou vide retourne "" avec ok=true pour être ignorée.
func markdownTableCells(s string) (string, bool) {
	if !strings.HasPrefix(s, "|") && !strings.HasSuffix(s, "|") && !strings.Contains(s, " | ") {
		return "", false
	}
	raw := strings.Split(s, "|")
	for len(raw) > 0 && strings.TrimSpace(raw[0]) == "" {
		raw = raw[1:]
	}
	for len(raw) > 0 && strings.TrimSpace(raw[len(raw)-1]) == "" {
		raw = raw[:len(raw)-1]
	}
	if len(raw) == 0 {
		return "", true
	}
	separator := true
	hasCell := false
	for _, cell := range raw {
		cell = strings.TrimSpace(cell)
		if cell == "" {
			continue
		}
		hasCell = true
		if !isTableSeparatorCell(cell) {
			separator = false
			break
		}
	}
	if !hasCell || separator {
		return "", true
	}
	parts := make([]string, 0, len(raw))
	for _, cell := range raw {
		if cleaned := cleanInlineMarkdown(strings.TrimSpace(cell)); cleaned != "" {
			parts = append(parts, cleaned)
		}
	}
	return strings.Join(parts, " · "), true
}

// isTableSeparatorCell reconnaît une cellule de séparation de tableau
// (uniquement « - », « : » et espaces, avec au moins un tiret).
func isTableSeparatorCell(cell string) bool {
	hasDash := false
	for _, r := range cell {
		switch r {
		case '-':
			hasDash = true
		case ':', ' ', '\t':
		default:
			return false
		}
	}
	return hasDash
}

// trimMarkdownHeading retire un préfixe ATX (# à ###### suivi d'un espace).
func trimMarkdownHeading(s string) (string, bool) {
	n := 0
	for n < len(s) && s[n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return s, false
	}
	if n < len(s) && s[n] != ' ' && s[n] != '\t' {
		return s, false
	}
	return strings.TrimSpace(s[n:]), true
}

// trimMarkdownListMarker retire une puce (-, *, +) ou une numérotation
// (1., 2)) suivie d'un espace.
func trimMarkdownListMarker(s string) (string, bool) {
	if len(s) >= 2 && (s[0] == '-' || s[0] == '*' || s[0] == '+') && (s[1] == ' ' || s[1] == '\t') {
		return strings.TrimSpace(s[2:]), true
	}
	i := 0
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == 0 || i >= len(s) {
		return s, false
	}
	if s[i] != '.' && s[i] != ')' {
		return s, false
	}
	if i+1 >= len(s) || (s[i+1] != ' ' && s[i+1] != '\t') {
		return s, false
	}
	return strings.TrimSpace(s[i+2:]), true
}

// cleanInlineMarkdown retire les marqueurs inline courants : images → alt,
// liens → texte, wikilinks → cible, backticks et emphases par paires. Les
// astérisques isolés sont conservés.
func cleanInlineMarkdown(s string) string {
	s = mdWikilinkPattern.ReplaceAllString(s, "$1")
	s = mdImagePattern.ReplaceAllString(s, "$1")
	s = mdLinkPattern.ReplaceAllString(s, "$1")
	s = strings.ReplaceAll(s, "`", "")
	s = strings.ReplaceAll(s, "**", "")
	s = strings.ReplaceAll(s, "__", "")
	s = strings.ReplaceAll(s, "~~", "")
	return strings.Join(strings.Fields(s), " ")
}
