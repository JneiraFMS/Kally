package textsearch

import (
	"reflect"
	"testing"
)

// TestFold : repliage casse/accents et ligatures pour une recherche
// insensible à la casse et aux accents.
func TestFold(t *testing.T) {
	tests := []struct {
		in   string
		want string
	}{
		{"Été À l'École", "ete a l'ecole"},
		{"Résolu", "resolu"},
		{"CŒUR et ÆTHER", "coeur et aether"},
		{"À suivre", "a suivre"},
		{"", ""},
	}
	for _, tt := range tests {
		if got := Fold(tt.in); got != tt.want {
			t.Errorf("Fold(%q) = %q, want %q", tt.in, got, tt.want)
		}
	}
}

// TestTokens : découpage sur les espaces après repliage, sans doublons.
func TestTokens(t *testing.T) {
	got := Tokens("  Résolu   résolu  [[KB-0001]] ")
	want := []string{"resolu", "[[kb-0001]]"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("Tokens() = %v, want %v", got, want)
	}
	if got := Tokens("   "); len(got) != 0 {
		t.Errorf("Tokens(vide) = %v, want vide", got)
	}
}

// TestMatches : tous les termes repliés doivent apparaître dans le texte.
func TestMatches(t *testing.T) {
	if !Matches("Le Correctif RÉSOLU est vérifié", Tokens("resolu verifie")) {
		t.Errorf("Matches() = false, want true")
	}
	if Matches("Le correctif est vérifié", Tokens("resolu verifie")) {
		t.Errorf("Matches() = true, want false")
	}
	if !Matches("n'importe quoi", nil) {
		t.Errorf("Matches(sans terme) = false, want true")
	}
}
