package pages

import (
	"regexp"
	"strings"

	kb "grz/internal/domain/kb"
)

// moduleSAP dérive le libellé du module SAP d'une KB depuis ses tags :
// un tag court purement alphabétique (2-4 lettres) est un code de module
// (mm, sd, fi…). Le tag générique « sap », les tags de projet (avec
// underscore), les tags longs et non alphabétiques sont ignorés ; sans
// module identifiable, la chaîne est vide (rien d'affiché, pas de fausse
// donnée).
func moduleSAP(tags []string) string {
	for _, tag := range tags {
		if tag == "sap" || strings.Contains(tag, "_") {
			continue
		}
		if len(tag) < 2 || len(tag) > 4 || !tCodeLetters.MatchString(tag) {
			continue
		}
		return "SAP " + strings.ToUpper(tag)
	}
	return ""
}

// tCodeLetters : tag module = uniquement des lettres (la validation
// domaine garantit déjà [a-z0-9_-]).
var tCodeLetters = regexp.MustCompile(`^[a-zA-Z]+$`)

// extractTCodes délègue l'extraction des transactions SAP au domaine
// (internal/domain/kb) : une seule source de vérité partagée par les cartes,
// le graphe et la bibliothèque locale.
func extractTCodes(text string) []string {
	return kb.ExtractTCodes(text)
}

// kBTcodes retourne les T-codes dérivés d'une KB : les sections cousues
// Notes + Résolution (l'Erreur est une trace brute, jamais liée).
func kBTcodes(k kb.KB) []string {
	return kb.KBTCodes(k)
}

// ModuleSAPFor expose la dérivation module aux adapters (bibliothèque
// locale) : un seul calcul, aucune règle dupliquée côté client — le
// serveur répond avec le libellé qu'il afficherait lui-même.
func ModuleSAPFor(tags []string) string {
	return moduleSAP(tags)
}

// TCodesFor expose l'extraction des T-codes (sections Notes + Résolution)
// aux adapters : même source de vérité que les cartes serveur.
func TCodesFor(notes, resolution string) []string {
	return extractTCodes(notes + "\n" + resolution)
}
