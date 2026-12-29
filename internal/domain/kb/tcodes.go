package kb

import (
	"regexp"
	"strings"
)

// tCodePattern : transaction SAP — 2 à 4 lettres suivi de 2 chiffres et
// d'une lettre variante optionnelle (ME22N, MM02, FB60, VA01N), référencée
// en notation logique /nME22N ou brute. RE2 n'ayant pas de lookahead, la
// délimitation est vérifiée après coup (tCodeAtBoundary).
var tCodePattern = regexp.MustCompile(`(?:/n)?([A-Z]{2,4}\d{2}[A-Z]?)`)

// ExtractTCodes repère les codes de transaction SAP dans un bloc de
// markdown, dédupliqués dans l'ordre d'apparition, borné à 3 (au-delà, le
// bandeau perd sa lisibilité).
func ExtractTCodes(text string) []string {
	var codes []string
	seen := map[string]bool{}
	for _, loc := range tCodePattern.FindAllStringSubmatchIndex(text, -1) {
		if !tCodeAtBoundary(text, loc[0], loc[1]) {
			continue
		}
		code := text[loc[2]:loc[3]]
		if seen[code] {
			continue
		}
		seen[code] = true
		codes = append(codes, code)
		if len(codes) == 3 {
			break
		}
	}
	return codes
}

// tCodeAtBoundary vérifie que le code reconnu est délimité : début/fin de
// texte ou caractère non alnum, avec tolérance du préfixe /n.
func tCodeAtBoundary(text string, start, end int) bool {
	beforeOk := start == 0 || !isAlnum(text[start-1])
	if !beforeOk && start >= 2 && text[start-1] == 'n' && text[start-2] == '/' {
		// préfixe /n toléré quand le slash lui-même est délimité
		beforeOk = start == 2 || !isAlnum(text[start-3])
	}
	afterOk := end == len(text) || !isAlnum(text[end])
	return beforeOk && afterOk
}

// isAlnum est le test alnum ASCII borné du pattern (les contenus sont
// français : les accents ne forment pas de codes).
func isAlnum(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

// KBTCodes retourne les T-codes d'une KB : les codes explicitement saisis
// d'abord, puis ceux extraits des sections Notes + Résolution (l'Erreur est
// une trace brute, jamais liée), dédupliqués et bornés à 3.
func KBTCodes(k KB) []string {
	codes := make([]string, 0, 3)
	seen := map[string]bool{}
	add := func(code string) {
		if seen[code] || len(codes) == 3 {
			return
		}
		seen[code] = true
		codes = append(codes, code)
	}
	for _, code := range k.TCodes {
		add(strings.ToUpper(code))
	}
	for _, code := range ExtractTCodes(k.Notes + "\n" + k.Resolution) {
		add(code)
	}
	return codes
}
