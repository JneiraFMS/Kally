package kb

import (
	"reflect"
	"testing"
)

func TestNormalizeTCodes(t *testing.T) {
	cases := []struct {
		raw  string
		want []string
	}{
		{"me21n, /nME22N ME21N", []string{"ME21N", "ME22N"}},
		{"SE16; se11\nST22", []string{"SE16", "SE11", "ST22"}},
		{"invalide, 123, ME21N", []string{"ME21N"}},
		{"", []string{}},
	}
	for _, tc := range cases {
		if got := NormalizeTCodes(tc.raw); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("NormalizeTCodes(%q) = %v, want %v", tc.raw, got, tc.want)
		}
	}
}

func TestNormalizeModule(t *testing.T) {
	cases := map[string]string{
		"SAP MM": "SAP MM", "mm": "mm", "MM/PP": "MM/PP", "": "",
		"  Materials   Management ": "Materials Management", "Achats": "Achats",
		"SAP": "SAP", " sap ": "sap", "M1": "M1",
	}
	for raw, want := range cases {
		if got := NormalizeModule(raw); got != want {
			t.Errorf("NormalizeModule(%q) = %q, want %q", raw, got, want)
		}
	}
}

func TestIsComplete(t *testing.T) {
	if IsComplete(KB{Erreur: "e", Notes: "n"}) {
		t.Errorf("sans résolution ne doit pas être complète")
	}
	if !IsComplete(KB{Erreur: "e", Notes: "n", Resolution: "r"}) {
		t.Errorf("Erreur+Notes+Résolution doit être complète")
	}
	if IsComplete(KB{Erreur: "  ", Notes: "n", Resolution: "r"}) {
		t.Errorf("espaces seuls ne comptent pas")
	}
}

func TestDuplicatesSameSymptom(t *testing.T) {
	items := []KB{
		{ID: "A", Erreur: "Please enter Purchasing org\nsuite"},
		{ID: "B", Erreur: "  please   ENTER purchasing org  "},
		{ID: "C", Erreur: "Autre symptôme"},
		{ID: "D", Erreur: ""},
	}
	if got := Duplicates(items, "A"); !reflect.DeepEqual(got, []string{"B"}) {
		t.Errorf("Duplicates(A) = %v, want [B]", got)
	}
	if got := Duplicates(items, "C"); len(got) != 0 {
		t.Errorf("Duplicates(C) = %v, want vide", got)
	}
	if got := Duplicates(items, "D"); len(got) != 0 {
		t.Errorf("Duplicates(D) = %v, want vide", got)
	}
}

func TestKBTCodesMergesExplicitAndExtracted(t *testing.T) {
	k := KB{
		TCodes: []string{"ME21N"},
		Notes:  "Utiliser ME22N puis FB60",
	}
	got := KBTCodes(k)
	want := []string{"ME21N", "ME22N", "FB60"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("KBTCodes() = %v, want %v", got, want)
	}
	// Borne à 3 codes au total.
	k2 := KB{TCodes: []string{"AA01", "BB02"}, Notes: "CC03 DD04"}
	if got := KBTCodes(k2); len(got) != 3 {
		t.Errorf("KBTCodes() doit être borné à 3 : %v", got)
	}
}
