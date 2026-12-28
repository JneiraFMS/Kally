// Package journal définit l'entité du journal quotidien : un jour identifié
// par sa date, composé d'une ou plusieurs entrées libres (markdown), à la
// Logseq. Une entrée legacy est une note unique sans heure ni métadonnées.
package journal

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	domainkb "grz/internal/domain/kb"
)

var (
	// ErrInvalidDate est retourné quand la date n'est pas au format YYYY-MM-DD
	// (séparateurs, bornes hors calendrier, ou valeur vide).
	ErrInvalidDate = errors.New("journal: date invalide (format attendu YYYY-MM-DD)")

	// ErrEmptyContent est retourné quand le contenu d'une entrée est vide.
	ErrEmptyContent = errors.New("journal: contenu vide")

	// ErrInvalidTime est retourné quand l'heure d'une entrée n'est pas vide
	// ni au format HH:MM (24 h).
	ErrInvalidTime = errors.New("journal: heure invalide (format attendu HH:MM)")

	// ErrInvalidKind est retourné quand le type d'une entrée est inconnu.
	ErrInvalidKind = errors.New("journal: type d'entrée invalide")

	// ErrInvalidKBLink est retourné quand la KB liée n'est pas un ID valide.
	ErrInvalidKBLink = errors.New("journal: KB liée invalide")

	// ErrNotFound est retourné quand le jour n'existe pas dans le repository.
	ErrNotFound = errors.New("journal: introuvable")
)

// DateLayout est le format canonique de la date d'un jour.
const DateLayout = "2006-01-02"

// Kind qualifie une entrée du journal.
type Kind string

const (
	// KindNote est une note libre (type par défaut d'une entrée legacy).
	KindNote Kind = "note"
	// KindResolved marque une résolution.
	KindResolved Kind = "resolu"
	// KindTodo marque un point à suivre.
	KindTodo Kind = "a_suivre"
)

// Item est une entrée du journal : une heure optionnelle (HH:MM), un type,
// une KB liée optionnelle et un contenu markdown libre.
type Item struct {
	Time    string
	Kind    Kind
	KBLink  string
	Content string
}

// Day est l'entité du domaine : un jour daté et ses entrées. La date sert
// d'identité (un fichier journal-<date>.md par jour).
type Day struct {
	Date  string
	Items []Item
}

// ValidateDate vérifie la forme canonique de la date et retourne
// ErrInvalidDate (mentionnant la valeur) sinon. Une date invalide est aussi
// un garde-fou d'attaque pour les adapters qui l'infèrent en nom de fichier.
func ValidateDate(date string) error {
	date = strings.TrimSpace(date)
	if _, err := time.Parse(DateLayout, date); err != nil {
		return fmt.Errorf("%w: %q", ErrInvalidDate, strings.TrimSpace(date))
	}
	return nil
}

// ValidateTime vérifie qu'une heure non vide est au format HH:MM (24 h).
func ValidateTime(hour string) error {
	if hour == "" {
		return nil
	}
	if !timePattern.MatchString(hour) {
		return fmt.Errorf("%w: %q", ErrInvalidTime, hour)
	}
	return nil
}

var timePattern = regexp.MustCompile(`^(?:[01]\d|2[0-3]):[0-5]\d$`)

// NormalizeKind normalise un type vide en KindNote et refuse les types
// inconnus.
func NormalizeKind(kind Kind) (Kind, error) {
	if kind == "" {
		return KindNote, nil
	}
	switch kind {
	case KindNote, KindResolved, KindTodo:
		return kind, nil
	default:
		return "", fmt.Errorf("%w: %q", ErrInvalidKind, string(kind))
	}
}

// NewItem valide et normalise une entrée du journal.
func NewItem(hour string, kind Kind, kbLink, content string) (Item, error) {
	normalizedKind, err := NormalizeKind(kind)
	if err != nil {
		return Item{}, err
	}
	if err := ValidateTime(hour); err != nil {
		return Item{}, err
	}
	kbLink = strings.TrimSpace(kbLink)
	if kbLink != "" {
		if err := domainkb.ValidateID(kbLink); err != nil {
			return Item{}, fmt.Errorf("%w: %q", ErrInvalidKBLink, kbLink)
		}
	}
	if strings.TrimSpace(content) == "" {
		return Item{}, ErrEmptyContent
	}
	return Item{
		Time:    hour,
		Kind:    normalizedKind,
		KBLink:  kbLink,
		Content: content,
	}, nil
}

// NewDay valide la date et les entrées puis retourne un Day prêt à l'emploi.
func NewDay(date string, items []Item) (Day, error) {
	date = strings.TrimSpace(date)
	if err := ValidateDate(date); err != nil {
		return Day{}, err
	}
	if len(items) == 0 {
		return Day{}, ErrEmptyContent
	}
	normalized := make([]Item, 0, len(items))
	for _, item := range items {
		valid, err := NewItem(item.Time, item.Kind, item.KBLink, item.Content)
		if err != nil {
			return Day{}, err
		}
		normalized = append(normalized, valid)
	}
	return Day{Date: date, Items: normalized}, nil
}

// Legacy indique si le jour est au format legacy : une seule note sans heure
// ni KB liée. C'est la forme brute historique de journal-<date>.md.
func (d Day) Legacy() bool {
	return len(d.Items) == 1 &&
		d.Items[0].Kind == KindNote &&
		d.Items[0].Time == "" &&
		d.Items[0].KBLink == ""
}

// DaysDesc retourne les jours triés du plus récent au plus ancien (les dates
// ISO se comparent lexicalement), sans muter la source.
func DaysDesc(days []Day) []Day {
	sorted := slices.Clone(days)
	slices.SortStableFunc(sorted, func(a, b Day) int {
		return strings.Compare(b.Date, a.Date)
	})
	return sorted
}

// NeighborDates retourne les dates entourant date dans le journal : prev est
// le jour précédent (plus ancien), next le jour suivant (plus récent). Une
// valeur est vide quand le voisin n'existe pas ; une date absente du
// journal n'a aucun voisin.
func NeighborDates(days []Day, date string) (prev, next string) {
	sorted := DaysDesc(days)
	for i, day := range sorted {
		if day.Date != date {
			continue
		}
		if i+1 < len(sorted) {
			prev = sorted[i+1].Date // plus ancien, juste en dessous
		}
		if i > 0 {
			next = sorted[i-1].Date // plus récent, juste au dessus
		}
	}
	return prev, next
}
