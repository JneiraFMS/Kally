package kb

import (
	"reflect"
	"testing"
)

// TestExtractTCodes : les transactions SAP sont extraites du markdown,
// dédupliquées dans l'ordre d'apparition, bornées à 3 et délimitées (ni
// collées à un mot, ni en minuscules).
func TestExtractTCodes(t *testing.T) {
	tests := []struct {
		name string
		text string
		want []string
	}{
		{"texte vide", "", nil},
		{"pas de code", "prix modifié manuellement dans le document", nil},
		{"code isolé", "via /nME22N", []string{"ME22N"}},
		{"code sans /n", "préférez MM02", []string{"MM02"}},
		{"code variante N", "créer par VA01N", []string{"VA01N"}},
		{"dédupliqué", "ME22N puis /nME22N encore", []string{"ME22N"}},
		{"ordre d'apparition", "ME21N et FB60", []string{"ME21N", "FB60"}},
		{"borne à 3", "ME21N ME22N MM02 FB60 MB1A", []string{"ME21N", "ME22N", "MM02"}},
		{"minuscule ignoré", "me22n dans une phrase", nil},
		{"collé à un mot", "surXME22N? pas un code", nil},
		{"notes et résolution combinées", "utiliser /nME02N ; sinon via MM03 révisons l'article", []string{"ME02N", "MM03"}},
		{"id KB cité non confondu", "voir KB12345", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := ExtractTCodes(tt.text); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ExtractTCodes(%q) = %v, want %v", tt.text, got, tt.want)
			}
		})
	}
}

// TestKBTCodes : l'extraction s'appuie sur Notes + Résolution (l'Erreur est
// une trace brute jamais liée).
func TestKBTCodes(t *testing.T) {
	k, err := NewKB("KB0001", "erreur brute /nME22N", "pousser /nME22N puis vérifier", "utiliser FB60", "mm")
	if err != nil {
		t.Fatalf("NewKB(): %v", err)
	}
	want := []string{"ME22N", "FB60"}
	if got := KBTCodes(k); !reflect.DeepEqual(got, want) {
		t.Errorf("KBTCodes(k) = %v, want %v", got, want)
	}
}
