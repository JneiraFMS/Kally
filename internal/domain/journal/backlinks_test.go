package journal

import "testing"

// TestBacklinks : rétroliens d'une KB — entrées citant la KB par KB liée
// explicite ou par wikilink [[...]], code ignoré, déduplication par entrée,
// jours du plus récent au plus ancien, entrées dans l'ordre du jour.
func TestBacklinks(t *testing.T) {
	days := []Day{
		{Date: "2026-11-01", Items: []Item{
			{Kind: KindNote, Content: "note sans rapport"},
			{Kind: KindResolved, KBLink: "KB-0001", Content: "lien métadonnée"},
		}},
		{Date: "2026-11-03", Items: []Item{
			{Time: "09:30", Kind: KindTodo, Content: "voir [[KB-0001]] et `[[KB-0001]]`"},
			{Time: "10:00", Kind: KindNote, Content: "```\n[[KB-0001]]\n```"},
			{Time: "11:00", Kind: KindNote, KBLink: "KB-0001", Content: "[[KB-0001]] doublon même entrée"},
			{Time: "12:00", Kind: KindNote, Content: "\\[[KB-0001]] échappé"},
		}},
		{Date: "2026-11-02", Items: []Item{
			{Kind: KindNote, Content: "cite [[KB-0002]] seulement"},
		}},
	}

	got := Backlinks(days, "KB-0001")
	if len(got) != 3 {
		t.Fatalf("Backlinks(KB-0001) = %+v, want 3 entrées", got)
	}
	if got[0].Date != "2026-11-03" || got[0].Item.Time != "09:30" {
		t.Errorf("Backlinks()[0] = %+v, want 2026-11-03 09:30", got[0])
	}
	if got[1].Date != "2026-11-03" || got[1].Item.Time != "11:00" {
		t.Errorf("Backlinks()[1] = %+v, want 2026-11-03 11:00", got[1])
	}
	if got[2].Date != "2026-11-01" || got[2].Item.Time != "" {
		t.Errorf("Backlinks()[2] = %+v, want 2026-11-01", got[2])
	}

	if none := Backlinks(days, "KB-9999"); len(none) != 0 {
		t.Errorf("Backlinks(KB-9999) = %+v, want vide", none)
	}
	if invalid := Backlinks(days, "../bad"); len(invalid) != 0 {
		t.Errorf("Backlinks(invalide) = %+v, want vide", invalid)
	}
}
