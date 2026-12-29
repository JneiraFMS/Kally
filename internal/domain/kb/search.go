package kb

import (
	"strings"

	"grz/internal/domain/textsearch"
)

// SearchField identifie le champ d'une KB d'où provient l'extrait affiché
// d'un résultat de recherche plein texte.
type SearchField string

const (
	// SearchFieldID désigne l'identifiant de la KB.
	SearchFieldID SearchField = "id"
	// SearchFieldTags désigne les tags de la KB.
	SearchFieldTags SearchField = "tags"
	// SearchFieldErreur désigne la trace brute Erreur / Symptôme.
	SearchFieldErreur SearchField = "erreur"
	// SearchFieldNotes désigne la section Notes / cause racine.
	SearchFieldNotes SearchField = "notes"
	// SearchFieldResolution désigne la section Résolution.
	SearchFieldResolution SearchField = "resolution"
)

// SearchCriteria décrit une recherche plein texte de KB : requête
// multi-termes (tous requis) et filtre tag optionnel. Un critère vide n'est
// pas filtré.
type SearchCriteria struct {
	Query string
	Tag   string
}

// Hit est un résultat de recherche : la KB correspondante et le champ
// prioritaire d'où tirer l'extrait (vide quand la requête est vide).
type Hit struct {
	KB    KB
	Field SearchField
}

// Search retourne les KB correspondant aux critères, dans l'ordre d'entrée :
// tous les termes repliés (casse/accents) doivent apparaître dans l'ID, les
// tags, l'Erreur, les Notes ou la Résolution ; un tag fourni restreint le
// résultat. Le champ d'extrait est celui qui contient le plus de termes
// distincts de la requête, les égalités étant départagées par la priorité
// Notes > Résolution > Erreur > Tags > ID.
func Search(kbs []KB, criteria SearchCriteria) []Hit {
	if criteria.Tag != "" {
		kbs = FilterByTag(kbs, criteria.Tag)
	}
	tokens := textsearch.Tokens(criteria.Query)
	hits := []Hit{}
	for _, k := range kbs {
		fields := searchableFields(k)
		haystack := make([]string, 0, len(fields))
		for _, field := range fields {
			haystack = append(haystack, field.value)
		}
		if !textsearch.Matches(strings.Join(haystack, "\n"), tokens) {
			continue
		}
		hits = append(hits, Hit{KB: k, Field: bestSearchField(fields, tokens)})
	}
	return hits
}

type searchFieldValue struct {
	field SearchField
	value string
}

// searchableFields retourne les champs recherchables dans l'ordre de priorité
// d'extraction : contenu riche d'abord, métadonnées ensuite.
func searchableFields(k KB) []searchFieldValue {
	return []searchFieldValue{
		{SearchFieldNotes, k.Notes},
		{SearchFieldResolution, k.Resolution},
		{SearchFieldErreur, k.Erreur},
		{SearchFieldTags, strings.Join(k.Tags, " ")},
		{SearchFieldID, k.ID},
	}
}

// bestSearchField choisit le champ d'extrait : celui qui contient le plus de
// termes distincts, égalité départagée par l'ordre de priorité (un champ qui
// les contient tous l'emporte immédiatement).
func bestSearchField(fields []searchFieldValue, tokens []string) SearchField {
	if len(tokens) == 0 {
		return ""
	}
	best := SearchField("")
	bestCount := 0
	for _, candidate := range fields {
		folded := textsearch.Fold(candidate.value)
		count := 0
		for _, token := range tokens {
			if strings.Contains(folded, token) {
				count++
			}
		}
		if count > bestCount {
			best, bestCount = candidate.field, count
			if count == len(tokens) {
				break
			}
		}
	}
	return best
}
