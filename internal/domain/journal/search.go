package journal

import (
	"strings"
	"unicode"
)

// SearchCriteria décrit une recherche dans le journal : texte libre
// multi-termes, type d'entrée optionnel et KB liée optionnelle. Un critère
// vide n'est pas filtré.
type SearchCriteria struct {
	Query string
	Kind  Kind
	KB    string
}

// Hit est un résultat de recherche : le jour et l'entrée correspondante.
type Hit struct {
	Date string
	Item Item
}

// Fold replie un texte pour la recherche : minuscules, accents retirés,
// ligatures françaises développées et apostrophe typographique normalisée.
// Le repliage sert aussi au surlignage côté présentation.
func Fold(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		b.WriteString(foldRune(r))
	}
	return b.String()
}

func foldRune(r rune) string {
	if r == '’' {
		return "'"
	}
	switch unicode.ToLower(r) {
	case 'à', 'á', 'â', 'ã', 'ä', 'å':
		return "a"
	case 'ç':
		return "c"
	case 'è', 'é', 'ê', 'ë':
		return "e"
	case 'ì', 'í', 'î', 'ï':
		return "i"
	case 'ñ':
		return "n"
	case 'ò', 'ó', 'ô', 'õ', 'ö':
		return "o"
	case 'ù', 'ú', 'û', 'ü':
		return "u"
	case 'ý', 'ÿ':
		return "y"
	case 'œ':
		return "oe"
	case 'æ':
		return "ae"
	default:
		return string(unicode.ToLower(r))
	}
}

// Tokens découpe une requête en termes de recherche repliés, sans doublon,
// dans l'ordre d'apparition.
func Tokens(query string) []string {
	fields := strings.Fields(Fold(query))
	tokens := make([]string, 0, len(fields))
	seen := make(map[string]bool, len(fields))
	for _, field := range fields {
		if field == "" || seen[field] {
			continue
		}
		seen[field] = true
		tokens = append(tokens, field)
	}
	return tokens
}

// Matches indique si tous les termes repliés apparaissent dans le texte
// replié.
func Matches(text string, tokens []string) bool {
	if len(tokens) == 0 {
		return true
	}
	folded := Fold(text)
	for _, token := range tokens {
		if !strings.Contains(folded, token) {
			return false
		}
	}
	return true
}

// Search retourne les entrées correspondant aux critères : requête
// multi-termes (tous requis) cherchée dans le contenu et les métadonnées
// (date, heure, type, KB liée), filtres type et KB, jours du plus récent au
// plus ancien et entrées dans l'ordre du jour.
func Search(days []Day, criteria SearchCriteria) []Hit {
	tokens := Tokens(criteria.Query)
	hits := []Hit{}
	for _, day := range DaysDesc(days) {
		for _, item := range day.Items {
			if criteria.Kind != "" && item.Kind != criteria.Kind {
				continue
			}
			if criteria.KB != "" && item.KBLink != criteria.KB {
				continue
			}
			haystack := strings.Join([]string{
				day.Date, item.Time, string(item.Kind), item.KBLink, item.Content,
			}, "\n")
			if !Matches(haystack, tokens) {
				continue
			}
			hits = append(hits, Hit{Date: day.Date, Item: item})
		}
	}
	return hits
}
