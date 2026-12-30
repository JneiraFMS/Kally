package kb

import (
	"regexp"
	"slices"
	"strings"
)

// NormalizeTCodes découpe une saisie de T-codes (virgules, espaces,
// points-virgules), retire le préfixe logique /n éventuel, met en
// majuscules, valide la forme d'une transaction SAP et déduplique dans
// l'ordre de saisie.
func NormalizeTCodes(raw string) []string {
	fields := strings.FieldsFunc(raw, func(r rune) bool {
		return r == ',' || r == ';' || r == ' ' || r == '\t' || r == '\n' || r == '\r'
	})
	codes := []string{}
	for _, field := range fields {
		code := strings.ToUpper(strings.TrimSpace(strings.TrimPrefix(field, "/n")))
		if !tCodeExact.MatchString(code) || slices.Contains(codes, code) {
			continue
		}
		codes = append(codes, code)
	}
	return codes
}

// tCodeExact valide un code de transaction saisi (même grammaire que
// ExtractTCodes, ancrée).
var tCodeExact = regexp.MustCompile(`^[A-Z]{2,4}\d{2}[A-Z]?$`)

// NormalizeModule nettoie un module libre saisi (code SAP court, domaine
// ou libellé : « MM », « Achats », « Materials Management »…) : les espaces
// de début/fin sont retirés et les espaces internes réduits à un seul, sans
// changer la casse ni les accents. Aucun texte n'est rejeté ni préfixé.
func NormalizeModule(raw string) string {
	return strings.Join(strings.Fields(raw), " ")
}

// IsComplete indique qu'une fiche porte les trois sections d'un incident
// complet : un symptôme, un diagnostic et une résolution.
func IsComplete(k KB) bool {
	return strings.TrimSpace(k.Erreur) != "" &&
		strings.TrimSpace(k.Notes) != "" &&
		strings.TrimSpace(k.Resolution) != ""
}

// SymptomKey normalise le symptôme d'une KB pour détecter les doublons :
// première ligne non vide de l'Erreur, minuscules, espaces réduits.
func SymptomKey(k KB) string {
	for _, line := range strings.Split(k.Erreur, "\n") {
		normalized := strings.Join(strings.Fields(strings.ToLower(line)), " ")
		if normalized != "" {
			return normalized
		}
	}
	return ""
}

// Duplicates retourne les IDs des autres KB partageant le même symptôme
// (SymptomKey non vide), triés par ID.
func Duplicates(items []KB, id string) []string {
	target := ByID(items, id)
	if target == nil {
		return nil
	}
	key := SymptomKey(*target)
	if key == "" {
		return nil
	}
	dups := []string{}
	for _, other := range items {
		if other.ID == id || SymptomKey(other) != key {
			continue
		}
		dups = append(dups, other.ID)
	}
	slices.Sort(dups)
	return dups
}
