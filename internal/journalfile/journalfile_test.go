package journalfile

import (
	"errors"
	"strings"
	"testing"

	domainjournal "grz/internal/domain/journal"
)

func mustDay(t *testing.T, date string, items ...domainjournal.Item) domainjournal.Day {
	t.Helper()
	day, err := domainjournal.NewDay(date, items)
	if err != nil {
		t.Fatalf("NewDay(%q): %v", date, err)
	}
	return day
}

// TestLegacyRoundTripExact : une journée legacy (une note simple) est
// sérialisée en markdown brut, sans en-tête ni marqueur, et relue à
// l'identique (y compris espaces et fins de ligne).
func TestLegacyRoundTripExact(t *testing.T) {
	for _, content := range []string{
		"note libre",
		"**Une** note\n\n- item 1\n",
		"ligne avec <!-- kally-journal:1 --> au milieu",
		"<!-- kally-entry: {\"kind\":\"note\"} -->",
	} {
		day := mustDay(t, "2026-11-03", domainjournal.Item{Kind: domainjournal.KindNote, Content: content})
		raw := Serialize(day)
		if raw != content {
			t.Errorf("Serialize(legacy) = %q, want contenu brut exact %q", raw, content)
		}
		parsed, err := Parse("2026-11-03", raw)
		if err != nil {
			t.Fatalf("Parse(legacy): %v", err)
		}
		if len(parsed.Items) != 1 || parsed.Items[0].Content != content || !parsed.Legacy() {
			t.Errorf("Parse(legacy) = %+v, want contenu exact legacy", parsed)
		}
	}
}

// TestStructuredRoundTripExact : le format structuré (en-tête + marqueurs
// JSON) préserve heure, type, KB liée et contenu exact, y compris les lignes
// qui ressemblent à un marqueur (échappées/restituées).
func TestStructuredRoundTripExact(t *testing.T) {
	day := mustDay(t, "2026-11-03",
		domainjournal.Item{Time: "09:30", Kind: domainjournal.KindResolved, KBLink: "KB-0001", Content: "**Résolu**\n\nligne 2"},
		domainjournal.Item{Time: "14:05", Kind: domainjournal.KindTodo, KBLink: "KB-0002", Content: "à suivre\n<!-- kally-entry: {\"kind\":\"note\"} -->\n\\<!-- kally-journal:1 -->"},
		domainjournal.Item{Time: "", Kind: domainjournal.KindNote, KBLink: "", Content: "note sans métadonnée mais dans un jour structuré"},
	)

	raw := Serialize(day)
	if !strings.HasPrefix(raw, journalHeader+"\n") {
		t.Fatalf("Serialize(structuré) sans en-tête: %q", raw)
	}
	if !strings.Contains(raw, `<!-- kally-entry: {"time":"09:30","kind":"resolu","kb":"KB-0001"} -->`) {
		t.Errorf("marqueur de l'entrée 1 absent: %q", raw)
	}

	parsed, err := Parse("2026-11-03", raw)
	if err != nil {
		t.Fatalf("Parse(structuré): %v", err)
	}
	if parsed.Legacy() {
		t.Errorf("Parse(structuré) marqué legacy")
	}
	if len(parsed.Items) != len(day.Items) {
		t.Fatalf("Parse(structuré) = %d entrées, want %d", len(parsed.Items), len(day.Items))
	}
	for i := range day.Items {
		if parsed.Items[i] != day.Items[i] {
			t.Errorf("entrée %d = %+v, want %+v", i, parsed.Items[i], day.Items[i])
		}
	}
}

// TestStructuredTrailingNewlines : les fins de ligne du contenu utilisateur
// sont préservées exactement par le round-trip structuré.
func TestStructuredTrailingNewlines(t *testing.T) {
	for _, content := range []string{"sans fin", "une fin\n", "deux fins\n\n", "\ndébut vide"} {
		day := mustDay(t, "2026-11-03",
			domainjournal.Item{Time: "08:00", Kind: domainjournal.KindNote, Content: content},
			domainjournal.Item{Time: "09:00", Kind: domainjournal.KindTodo, Content: "autre"},
		)
		raw := Serialize(day)
		parsed, err := Parse("2026-11-03", raw)
		if err != nil {
			t.Fatalf("Parse(%q): %v", content, err)
		}
		if parsed.Items[0].Content != content {
			t.Errorf("contenu aller-retour = %q, want %q", parsed.Items[0].Content, content)
		}
	}
}

// TestStructuredCorruptFallbackLegacy : un en-tête structuré corrompu
// retombe sur le format legacy en conservant tout le fichier comme contenu
// (compatibilité totale : aucune donnée perdue, fichier brut jamais mangé).
func TestStructuredCorruptFallbackLegacy(t *testing.T) {
	cases := []struct {
		name string
		raw  string
	}{
		{"entrée invalide", journalHeader + "\n<!-- kally-entry: pas du json -->\ntexte"},
		{"champ inconnu", journalHeader + "\n<!-- kally-entry: {\"time\":\"09:30\",\"kind\":\"inconnu\",\"kb\":\"\"} -->\ntexte"},
		{"heure invalide", journalHeader + "\n<!-- kally-entry: {\"time\":\"99:99\",\"kind\":\"note\",\"kb\":\"\"} -->\ntexte"},
		{"kb invalide", journalHeader + "\n<!-- kally-entry: {\"time\":\"\",\"kind\":\"note\",\"kb\":\"pas un id\"} -->\ntexte"},
		{"contenu vide", journalHeader + "\n<!-- kally-entry: {\"time\":\"\",\"kind\":\"note\",\"kb\":\"\"} -->\n"},
		{"aucune entrée", journalHeader + "\n"},
		{"marqueur mal formé", journalHeader + "\ntexte brut"},
	}
	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			parsed, err := Parse("2026-11-03", tt.raw)
			if err != nil {
				t.Fatalf("Parse(%s) a échoué: %v", tt.name, err)
			}
			if !parsed.Legacy() || parsed.Items[0].Content != tt.raw {
				t.Errorf("Parse(%s) = %+v, want fallback legacy contenu brut", tt.name, parsed)
			}
		})
	}
}

// TestParseEmpty : un fichier vide n'est pas une entrée valide.
func TestParseEmpty(t *testing.T) {
	for _, raw := range []string{"", "   \n"} {
		if _, err := Parse("2026-11-03", raw); !errors.Is(err, domainjournal.ErrEmptyContent) {
			t.Errorf("Parse(%q) = %v, want ErrEmptyContent", raw, err)
		}
	}
}

// TestParseUserIdHeaderLine : un contenu utilisateur qui commence par
// l'en-tête du codec sans être un véritable fichier structuré valide retombe
// en legacy intact.
func TestParseUserIdHeaderLine(t *testing.T) {
	raw := journalHeader + "\ncontenu écrit à la main sans marqueur"
	parsed, err := Parse("2026-11-03", raw)
	if err != nil {
		t.Fatalf("Parse(): %v", err)
	}
	if !parsed.Legacy() || parsed.Items[0].Content != raw {
		t.Errorf("fallback = %+v, want brut", parsed)
	}
}
