package kbfile

import (
	"reflect"
	"strings"
	"testing"

	domainkb "grz/internal/domain/kb"
)

// TestMetadataRoundTrip : les métadonnées optionnelles de l'éditeur unifié
// (titre, module, T-codes, lien externe) traversent le format fichier sans
// altérer les fiches historiques (tags seuls).
func TestMetadataRoundTrip(t *testing.T) {
	item := domainkb.KB{
		ID:         "KB-0042",
		Erreur:     "Message",
		Notes:      "Notes",
		Resolution: "Résolution",
		Tags:       []string{"mm", "cc_flow"},
		Titre:      "Titre de note",
		Module:     "MM",
		TCodes:     []string{"ME21N", "ME22N"},
		Link:       "https://example.test/ticket/42",
	}
	raw := Serialize(item)
	for _, want := range []string{
		"titre: Titre de note\n", "module: MM\n", "tcodes: ME21N, ME22N\n", "link: https://example.test/ticket/42\n",
	} {
		if !strings.Contains(raw, want) {
			t.Errorf("Serialize sans %q:\n%s", want, raw)
		}
	}
	back := Parse("KB-0042", raw)
	if back.Titre != item.Titre || back.Module != item.Module || back.Link != item.Link {
		t.Errorf("métadonnées perdues: %+v", back)
	}
	if !reflect.DeepEqual(back.TCodes, item.TCodes) {
		t.Errorf("TCodes = %v, want %v", back.TCodes, item.TCodes)
	}
	if !reflect.DeepEqual(back.Tags, item.Tags) {
		t.Errorf("Tags = %v, want %v", back.Tags, item.Tags)
	}
}

// TestLegacyFormatUnchanged : sans métadonnées optionnelles, le front
// matter reste strictement `tags: [...]`.
func TestLegacyFormatUnchanged(t *testing.T) {
	raw := Serialize(domainkb.KB{ID: "K", Tags: []string{"a"}})
	if !strings.HasPrefix(raw, "---\ntags: [a]\n---\n\n# K\n") {
		t.Errorf("format historique modifié:\n%s", raw)
	}
	if strings.Contains(raw, "titre:") || strings.Contains(raw, "module:") || strings.Contains(raw, "tcodes:") || strings.Contains(raw, "link:") {
		t.Errorf("métadonnées vides écrites dans le fichier:\n%s", raw)
	}
}
