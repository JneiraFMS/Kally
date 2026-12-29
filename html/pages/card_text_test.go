package pages

import (
	"strings"
	"testing"
)

// TestPlainCardPreview : titre/extrait texte brut. L'Erreur (trace brute)
// n'est jamais nettoyée ; le repli Notes (markdown) retire les marqueurs de
// bloc et d'inline, joint les cellules de tableau par « · » et ignore les
// lignes séparatrices.
func TestPlainCardPreview(t *testing.T) {
	cases := []struct {
		name         string
		erreur       string
		notes        string
		wantTitle    string
		wantExcerpt  string
		wantFallback bool
	}{
		{
			name:         "erreur brute avec étoiles intacte",
			erreur:       "Material *** not maintained\nstack line",
			notes:        "## Notes markdown\nà ne pas utiliser",
			wantTitle:    "Material *** not maintained",
			wantExcerpt:  "stack line",
			wantFallback: false,
		},
		{
			name:         "heading Notes sans perdre la numérotation",
			notes:        "## 1. Transactions SAP essentielles\n\nSuite des notes",
			wantTitle:    "1. Transactions SAP essentielles",
			wantExcerpt:  "Suite des notes",
			wantFallback: true,
		},
		{
			name:         "tableau : cellules jointes et séparateur ignoré",
			notes:        "| Transaction | Fonction | Utilisation |\n| --- | --- | --- |\n| ME21N | Créer | Achat |",
			wantTitle:    "Transaction · Fonction · Utilisation",
			wantExcerpt:  "ME21N · Créer · Achat",
			wantFallback: true,
		},
		{
			name:         "ligne séparatrice seule ignorée avant le titre",
			notes:        "| --- | --- |\n| A | B |",
			wantTitle:    "A · B",
			wantExcerpt:  "",
			wantFallback: true,
		},
		{
			name:         "marqueurs inline retirés",
			notes:        "**Gras** __fort__ ~~ancien~~ `code` [lien](https://exemple.test) ![Schéma](img.png) [[KB-0001]]",
			wantTitle:    "Gras fort ancien code lien Schéma KB-0001",
			wantExcerpt:  "",
			wantFallback: true,
		},
		{
			name:         "astérisque isolé conservé",
			notes:        "Calcul 2 * 3 = 6",
			wantTitle:    "Calcul 2 * 3 = 6",
			wantExcerpt:  "",
			wantFallback: true,
		},
		{
			name:         "puce retirée",
			notes:        "- Puce\n* Suite",
			wantTitle:    "Puce",
			wantExcerpt:  "Suite",
			wantFallback: true,
		},
		{
			name:         "numérotation de liste retirée",
			notes:        "1. Premier\n2) Deuxième",
			wantTitle:    "Premier",
			wantExcerpt:  "Deuxième",
			wantFallback: true,
		},
		{
			name:         "citation retirée",
			notes:        "> Citation",
			wantTitle:    "Citation",
			wantExcerpt:  "",
			wantFallback: true,
		},
		{
			name:         "erreur vide en espaces bascule sur Notes",
			erreur:       " \n\t",
			notes:        "Titre des notes",
			wantTitle:    "Titre des notes",
			wantExcerpt:  "",
			wantFallback: true,
		},
		{
			name:         "tout vide",
			erreur:       "",
			notes:        " \n ",
			wantTitle:    "Sans titre renseigné",
			wantExcerpt:  "",
			wantFallback: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := PlainCardPreview(tc.erreur, tc.notes)
			if got.Title != tc.wantTitle {
				t.Errorf("Title = %q, want %q", got.Title, tc.wantTitle)
			}
			if got.Excerpt != tc.wantExcerpt {
				t.Errorf("Excerpt = %q, want %q", got.Excerpt, tc.wantExcerpt)
			}
			if got.Fallback != tc.wantFallback {
				t.Errorf("Fallback = %v, want %v", got.Fallback, tc.wantFallback)
			}
		})
	}
}

// TestPlainCardPreviewExcerptTruncatesAt140Runes : l'extrait est borné à
// 140 runes (les accents comptent pour une rune), signe d'élision compris.
func TestPlainCardPreviewExcerptTruncatesAt140Runes(t *testing.T) {
	got := PlainCardPreview("", "Titre\n"+strings.Repeat("é", 200))

	if len([]rune(got.Excerpt)) != 143 {
		t.Errorf("longueur extrait = %d runes, want 143", len([]rune(got.Excerpt)))
	}
	if !strings.HasSuffix(got.Excerpt, "...") {
		t.Errorf("extrait tronqué sans ellipse : %q", got.Excerpt)
	}
}
