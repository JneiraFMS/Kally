package pages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"grz/internal/kbfile"
)

func TestParseCheatSheetCategoriesAndRows(t *testing.T) {
	sample := `## 1. Transactions SAP essentielles
| Transaction | Fonction |
| --- | --- |
| ` + "`SE11`" + ` | Dictionnaire |
| [[SE16]] | Tables |

## 2. Achats – PR
| Transaction | Description |
| --- | --- |
| ` + "`ME51N`" + ` | Créer une PR |

## 3. Commandes fournisseurs – PO
| Transaction | Description |
| --- | --- |
| ` + "`ME21N`" + ` | Créer une PO |

## 4. Fournisseurs
| Transaction | Description |
| --- | --- |
| ` + "`XK03`" + ` | Afficher |

## 7. IDocs et interfaces SAP
| Transaction | Description |
| --- | --- |
| ` + "`WE02`" + ` | Afficher IDocs |

## 8. Correspondance entre les tables (jointures)
| Table source | Table cible |
| --- | --- |
| ` + "`EKKO`" + ` | ` + "`EKPO`" + ` |
`
	cats := ParseCheatSheet(sample)
	wantTitles := []string{"Transactions essentielles", "Achats PR/PO", "Fournisseurs & Stocks", "IDocs & Interfaces", "Jointures & Cas pratiques"}
	if len(cats) != len(wantTitles) {
		t.Fatalf("catégories = %d, want %d", len(cats), len(wantTitles))
	}
	for i, want := range wantTitles {
		if cats[i].Title != want {
			t.Errorf("catégorie %d = %q, want %q", i, cats[i].Title, want)
		}
		if len(cats[i].Sections) == 0 {
			t.Errorf("catégorie %q sans section", want)
		}
	}
	if cats[0].Sections[0].Blocks[0].Rows[0][0] != "SE11" {
		t.Errorf("nettoyage backticks échoué : %q", cats[0].Sections[0].Blocks[0].Rows[0][0])
	}
	if cats[0].Sections[0].Blocks[0].Rows[1][0] != "SE16" {
		t.Errorf("nettoyage wikilink échoué : %q", cats[0].Sections[0].Blocks[0].Rows[1][0])
	}
}

func TestParseRealCheatSheet(t *testing.T) {
	path := filepath.Join("..", "..", "data", "kb", "SAP-CHEAT-SHEET.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Skipf("données d'exemple absentes: %v", err)
	}
	item := kbfile.Parse("SAP-CHEAT-SHEET", string(data))
	cats := ParseCheatSheet(item.Notes)
	wantTitles := []string{"Transactions essentielles", "Achats PR/PO", "Fournisseurs & Stocks", "IDocs & Interfaces", "Jointures & Cas pratiques"}
	if len(cats) != len(wantTitles) {
		t.Fatalf("catégories réelles = %d, want %d", len(cats), len(wantTitles))
	}
	for i, want := range wantTitles {
		if cats[i].Title != want {
			t.Errorf("catégorie %d = %q, want %q", i, cats[i].Title, want)
		}
	}
	// La table ME21N (PO) est présente dans Achats PR/PO.
	html := renderedPage(t, PageCheatSheet("/cheatsheet", item.Notes, true))
	for _, want := range []string{
		`id="cheat-search"`, `placeholder="Rechercher une transaction, une table, un champ…"`,
		`data-cheat-tab="essentielles"`, `data-cheat-tab="achats"`, `data-cheat-tab="fournisseurs"`,
		`data-cheat-tab="idocs"`, `data-cheat-tab="jointures"`,
		`data-cheat-panel="essentielles"`, `class="cheat-table"`, `class="cheat-code"`,
		`data-copy-code="ME21N"`, `data-copy-code="EKKO"`, `id="cheat-count"`,
		`Transactions essentielles`, `Achats PR/PO`, `Fournisseurs &amp; Stocks`,
		`IDocs &amp; Interfaces`, `Jointures &amp; Cas pratiques`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page aide-mémoire sans %q", want)
		}
	}
}

func TestPageCheatSheetEmptyState(t *testing.T) {
	html := renderedPage(t, PageCheatSheet("/cheatsheet", "", false))
	for _, want := range []string{
		`Aide-mémoire SAP`, `Aucun aide-mémoire disponible.`, `La fiche SAP-CHEAT-SHEET est introuvable`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("état vide aide-mémoire sans %q", want)
		}
	}
}

func TestCheatSheetScriptContract(t *testing.T) {
	js := readAsset(t, "cheatsheet.js")
	for _, want := range []string{
		"data-cheat-tab", "data-cheat-panel", "cheat-search", "cheat-count", "cheat-empty",
	} {
		if !strings.Contains(js, want) {
			t.Errorf("cheatsheet.js sans %q", want)
		}
	}
}
