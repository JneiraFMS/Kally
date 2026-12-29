package pages

import (
	"strings"

	"grz/internal/domain/textsearch"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// searchSnippetRunes borne la longueur de l'extrait affiché pour chaque
// résultat de recherche plein texte (journal et KB).
const searchSnippetRunes = 220

// highlightSnippet prépare l'extrait affiché : espaces normalisés, fenêtre
// centrée sur la première correspondance si le contenu dépasse maxRunes,
// puis surlignage des termes de la requête. maxRunes <= 0 utilise la borne
// partagée searchSnippetRunes.
func highlightSnippet(content, query string, maxRunes int) gomponents.Node {
	if maxRunes <= 0 {
		maxRunes = searchSnippetRunes
	}
	text := strings.Join(strings.Fields(content), " ")
	runes := []rune(text)
	tokens := textsearch.Tokens(query)
	if len(runes) > maxRunes {
		startRune := 0
		if len(tokens) > 0 {
			folded, starts := foldWithStarts(text)
			best := -1
			for _, token := range tokens {
				idx := strings.Index(folded, token)
				if idx < 0 {
					continue
				}
				if best < 0 || idx < best {
					best = idx
				}
			}
			if best >= 0 {
				startRune = runeAtOffset(starts, best, false)
			}
		}
		windowStart := startRune - maxRunes/3
		if windowStart < 0 {
			windowStart = 0
		}
		if windowStart > len(runes)-maxRunes {
			windowStart = len(runes) - maxRunes
		}
		end := windowStart + maxRunes
		snippet := string(runes[windowStart:end])
		if windowStart > 0 {
			snippet = "… " + snippet
		}
		if end < len(runes) {
			snippet += " …"
		}
		text = snippet
	}
	return highlightText(text, tokens)
}

// textRange est une plage de runes (fin exclusive) à surligner.
type textRange struct {
	start int
	end   int
}

// highlightText construit le texte avec des <mark> autour des occurrences
// des termes (recherche insensible casse/accents).
func highlightText(text string, tokens []string) gomponents.Node {
	ranges := highlightRanges(text, tokens)
	if len(ranges) == 0 {
		return gomponents.Text(text)
	}
	runes := []rune(text)
	nodes := make([]gomponents.Node, 0, len(ranges)*2+1)
	pos := 0
	for _, r := range ranges {
		if r.start > pos {
			nodes = append(nodes, gomponents.Text(string(runes[pos:r.start])))
		}
		nodes = append(nodes, Mark(
			Class("search-mark"),
			gomponents.Text(string(runes[r.start:r.end])),
		))
		pos = r.end
	}
	if pos < len(runes) {
		nodes = append(nodes, gomponents.Text(string(runes[pos:])))
	}
	return gomponents.Group(nodes)
}

// highlightRanges localise les occurrences des termes repliés dans le texte,
// les convertit en plages de runes et fusionne les chevauchements.
func highlightRanges(text string, tokens []string) []textRange {
	if len(tokens) == 0 {
		return nil
	}
	folded, starts := foldWithStarts(text)
	var ranges []textRange
	for _, token := range tokens {
		if token == "" {
			continue
		}
		searchFrom := 0
		for searchFrom < len(folded) {
			idx := strings.Index(folded[searchFrom:], token)
			if idx < 0 {
				break
			}
			start := searchFrom + idx
			end := start + len(token)
			ri := runeAtOffset(starts, start, false)
			rj := runeAtOffset(starts, end, true)
			if ri >= 0 && rj > ri {
				ranges = append(ranges, textRange{start: ri, end: rj})
			}
			searchFrom = end
		}
	}
	if len(ranges) == 0 {
		return nil
	}
	// Tri simple par début (les plages sont peu nombreuses).
	for i := 1; i < len(ranges); i++ {
		for j := i; j > 0 && ranges[j-1].start > ranges[j].start; j-- {
			ranges[j-1], ranges[j] = ranges[j], ranges[j-1]
		}
	}
	merged := []textRange{ranges[0]}
	for _, r := range ranges[1:] {
		last := &merged[len(merged)-1]
		if r.start <= last.end {
			if r.end > last.end {
				last.end = r.end
			}
			continue
		}
		merged = append(merged, r)
	}
	return merged
}

// foldWithStarts replie le texte en conservant, pour chaque rune d'origine
// (plus la fin), l'offset de sa forme repliée dans la chaîne dépliée.
func foldWithStarts(text string) (string, []int) {
	runes := []rune(text)
	starts := make([]int, len(runes)+1)
	var b strings.Builder
	b.Grow(len(text))
	for i, r := range runes {
		starts[i] = b.Len()
		b.WriteString(textsearch.Fold(string(r)))
	}
	starts[len(runes)] = b.Len()
	return b.String(), starts
}

// runeAtOffset convertit un offset d'octets de la forme repliée en index de
// rune d'origine (début ou fin de correspondance).
func runeAtOffset(starts []int, offset int, end bool) int {
	n := len(starts) - 1
	for i := 0; i < n; i++ {
		if end {
			if starts[i] < offset && offset <= starts[i+1] {
				return i + 1
			}
			continue
		}
		if starts[i] <= offset && offset < starts[i+1] {
			return i
		}
	}
	return -1
}
