package journal

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func mustItem(t *testing.T, hour string, kind Kind, kbLink, content string) Item {
	t.Helper()
	item, err := NewItem(hour, kind, kbLink, content)
	if err != nil {
		t.Fatalf("NewItem(%q, %q, %q): %v", hour, kind, kbLink, err)
	}
	return item
}

func mustDay(t *testing.T, date string, items ...Item) Day {
	t.Helper()
	day, err := NewDay(date, items)
	if err != nil {
		t.Fatalf("NewDay(%q): %v", date, err)
	}
	return day
}

// TestNewDay : un jour de journal = une date canonique + au moins une
// entrée (heure optionnelle, type, KB liée optionnelle, markdown libre).
func TestNewDay(t *testing.T) {
	item := mustItem(t, "09:30", KindResolved, "KB-0001", "**Une note** libre\n\n- point un")
	day, err := NewDay("2026-11-03", []Item{item})
	if err != nil {
		t.Fatalf("NewDay() inattendu: %v", err)
	}
	if day.Date != "2026-11-03" || len(day.Items) != 1 || day.Items[0].Content != item.Content {
		t.Errorf("NewDay() = %+v, want date 2026-11-03 + contenu tel quel", day)
	}
	if day.Legacy() {
		t.Errorf("NewDay() avec type résolu marqué legacy")
	}
}

// TestNewDayLegacy : une journée d'une seule note sans heure ni KB liée est
// le format legacy (fichier brut, sans en-tête).
func TestNewDayLegacy(t *testing.T) {
	legacy := mustDay(t, "2026-11-03", Item{Kind: KindNote, Content: "note libre"})
	if !legacy.Legacy() {
		t.Errorf("Day legacy non détecté")
	}
	structured := mustDay(t, "2026-11-03",
		mustItem(t, "", KindNote, "", "note libre"),
		mustItem(t, "10:00", KindResolved, "", "résolu"),
	)
	if structured.Legacy() {
		t.Errorf("Day multi-entrées marqué legacy")
	}
	if mustDay(t, "2026-11-03", mustItem(t, "10:00", KindNote, "", "x")).Legacy() {
		t.Errorf("une note horodatée ne doit pas être marquée legacy")
	}
}

// TestKindParDefaut : un type vide vaut note ; un type inconnu est refusé.
func TestKindParDefaut(t *testing.T) {
	item := mustItem(t, "", "", "", "contenu")
	if item.Kind != KindNote {
		t.Errorf("Kind vide = %q, want %q", item.Kind, KindNote)
	}
	for _, kind := range []Kind{KindNote, KindResolved, KindTodo} {
		if _, err := NewItem("", kind, "", "contenu"); err != nil {
			t.Errorf("NewItem(kind=%q) inattendu: %v", kind, err)
		}
	}
	if _, err := NewItem("", Kind("inconnu"), "", "contenu"); !errors.Is(err, ErrInvalidKind) {
		t.Errorf("NewItem(kind inconnu) = %v, want ErrInvalidKind", err)
	}
}

// TestNewDayDateInvalide : tout ce qui ne respecte pas YYYY-MM-DD est refusé
// (séparateurs, hors bornes — 30 février —, inversion jour/mois ou chemin).
func TestNewDayDateInvalide(t *testing.T) {
	for _, date := range []string{"", "2026/11/03", "2026-02-30", "03-11-2026", "2026-01-01/..", "journal", "2026-1-1"} {
		if _, err := NewDay(date, []Item{{Kind: KindNote, Content: "contenu"}}); !errors.Is(err, ErrInvalidDate) {
			t.Errorf("NewDay(%q) error = %v, want ErrInvalidDate", date, err)
		}
	}
	if err := ValidateDate("2026-02-30"); !errors.Is(err, ErrInvalidDate) {
		t.Errorf("ValidateDate(30 février) = %v, want ErrInvalidDate", err)
	}
}

// TestNewDayContenuVide : un contenu vide (ou blanc) est refusé — une entrée
// de journal sans texte n'a aucune raison d'être persistée.
func TestNewDayContenuVide(t *testing.T) {
	if _, err := NewDay("2026-11-03", []Item{{Kind: KindNote, Content: ""}}); !errors.Is(err, ErrEmptyContent) {
		t.Errorf("NewDay() content vide = %v, want ErrEmptyContent", err)
	}
	if _, err := NewDay("2026-11-03", []Item{{Kind: KindNote, Content: "   \n  "}}); !errors.Is(err, ErrEmptyContent) {
		t.Errorf("NewDay() content blanc = %v, want ErrEmptyContent", err)
	}
	if _, err := NewDay("2026-11-03", nil); !errors.Is(err, ErrEmptyContent) {
		t.Errorf("NewDay() sans entrée = %v, want ErrEmptyContent", err)
	}
}

// TestNewItemValidation : heure HH:MM (ou vide) et KB liée (ID valide ou
// vide) sont validées par le domaine.
func TestNewItemValidation(t *testing.T) {
	for _, hour := range []string{"", "00:00", "09:30", "23:59"} {
		if _, err := NewItem(hour, KindNote, "", "contenu"); err != nil {
			t.Errorf("NewItem(hour=%q) inattendu: %v", hour, err)
		}
	}
	for _, hour := range []string{"9:30", "24:00", "12:60", "midi", "09:30:00"} {
		if _, err := NewItem(hour, KindNote, "", "contenu"); !errors.Is(err, ErrInvalidTime) {
			t.Errorf("NewItem(hour=%q) = %v, want ErrInvalidTime", hour, err)
		}
	}
	if _, err := NewItem("09:30", KindNote, "KB-0001", "contenu"); err != nil {
		t.Errorf("NewItem(KB valide) inattendu: %v", err)
	}
	for _, link := range []string{"KB 0001", "KB/1", "pas un id"} {
		if _, err := NewItem("", KindNote, link, "contenu"); !errors.Is(err, ErrInvalidKBLink) {
			t.Errorf("NewItem(KB=%q) = %v, want ErrInvalidKBLink", link, err)
		}
	}
}

// TestValidateDateInvalideFmt : l'erreur embarque la valeur fautive.
func TestValidateDateInvalideFmt(t *testing.T) {
	err := ValidateDate("brouillon")
	if err == nil || !errors.Is(err, ErrInvalidDate) || !strings.Contains(err.Error(), "brouillon") {
		t.Errorf("ValidateDate() = %v, want ErrInvalidDate mentionnant la valeur", err)
	}
}

// TestDaysDesc : les jours sont triés de la plus récente à la plus ancienne,
// sans muter la source (les dates ISO se comparent lexicalement).
func TestDaysDesc(t *testing.T) {
	days := []Day{
		mustDay(t, "2026-01-15", Item{Kind: KindNote, Content: "ancienne"}),
		mustDay(t, "2026-11-03", Item{Kind: KindNote, Content: "recente"}),
		mustDay(t, "2026-02-10", Item{Kind: KindNote, Content: "milieu"}),
	}
	source := slices.Clone(days)

	got := DaysDesc(days)
	want := []string{"2026-11-03", "2026-02-10", "2026-01-15"}
	for i, day := range got {
		if day.Date != want[i] {
			t.Errorf("DaysDesc() position %d = %q, want %q", i, day.Date, want[i])
		}
	}
	if !slices.EqualFunc(days, source, func(a, b Day) bool { return a.Date == b.Date }) {
		t.Errorf("DaysDesc() a muté la liste source")
	}
}

// TestNeighborDates : navigation journal du jour précédent (plus ancien) et
// du jour suivant (plus récent), comme un journal Logseq.
func TestNeighborDates(t *testing.T) {
	days := []Day{
		mustDay(t, "2026-11-03", Item{Kind: KindNote, Content: "e"}),
		mustDay(t, "2026-11-02", Item{Kind: KindNote, Content: "e"}),
		mustDay(t, "2026-11-01", Item{Kind: KindNote, Content: "e"}),
		mustDay(t, "2026-10-30", Item{Kind: KindNote, Content: "e"}),
	}

	cases := []struct {
		date       string
		prev, next string
	}{
		{"2026-11-01", "2026-10-30", "2026-11-02"}, // milieu : les deux
		{"2026-11-03", "2026-11-02", ""},           // la plus récente : pas de suivant
		{"2026-10-30", "", "2026-11-01"},           // la plus ancienne : pas de précédent
		{"2026-09-01", "", ""},                     // absente
	}
	for _, tt := range cases {
		prev, next := NeighborDates(days, tt.date)
		if prev != tt.prev || next != tt.next {
			t.Errorf("NeighborDates(%q) = (%q, %q), want (%q, %q)", tt.date, prev, next, tt.prev, tt.next)
		}
	}
}

// TestDateLayoutConst : la disposition de date canonique est exposée et
// vaut exactement ce que le domaine accepte.
func TestDateLayoutConst(t *testing.T) {
	if _, err := time.Parse(DateLayout, "2026-11-03"); err != nil {
		t.Errorf("DateLayout=%q n'accepte pas une date canonique: %v", DateLayout, err)
	}
}
