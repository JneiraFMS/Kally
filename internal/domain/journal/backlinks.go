package journal

import (
	"slices"

	domainkb "grz/internal/domain/kb"
	"grz/internal/domain/wikilink"
)

// Backlink est une entrée du journal qui cite une KB : la date du jour et
// l'entrée correspondante.
type Backlink struct {
	Date string
	Item Item
}

// Backlinks retourne les entrées du journal qui citent kbID, soit par la KB
// liée explicite (Item.KBLink), soit par un wikilink [[kbID]] valide dans
// le contenu markdown (mêmes règles que les KB : code et liens échappés
// ignorés). Chaque entrée apparaît au plus une fois, les jours du plus
// récent au plus ancien et les entrées dans l'ordre du jour.
func Backlinks(days []Day, kbID string) []Backlink {
	backlinks := []Backlink{}
	if domainkb.ValidateID(kbID) != nil {
		return backlinks
	}
	target := wikilink.Target(kbID)
	for _, day := range DaysDesc(days) {
		for _, item := range day.Items {
			if item.KBLink == kbID || slices.Contains(wikilink.Parse(item.Content), target) {
				backlinks = append(backlinks, Backlink{Date: day.Date, Item: item})
			}
		}
	}
	return backlinks
}
