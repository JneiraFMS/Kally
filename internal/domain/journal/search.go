package journal

import (
	"strings"

	"grz/internal/domain/textsearch"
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

// Search retourne les entrées correspondant aux critères : requête
// multi-termes (tous requis) cherchée dans le contenu et les métadonnées
// (date, heure, type, KB liée), filtres type et KB, jours du plus récent au
// plus ancien et entrées dans l'ordre du jour.
func Search(days []Day, criteria SearchCriteria) []Hit {
	tokens := textsearch.Tokens(criteria.Query)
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
			if !textsearch.Matches(haystack, tokens) {
				continue
			}
			hits = append(hits, Hit{Date: day.Date, Item: item})
		}
	}
	return hits
}
