package pages

import (
	"strings"
	"testing"

	kb "grz/internal/domain/kb"
)

func TestPageAccueilLocalLibraryAnchors(t *testing.T) {
	k := sampleKB(t, "KB1", "e", "n", "r", "cc_flow")
	html := renderedPage(t, PageAccueil("/", []kb.KB{k}))
	for _, want := range []string{
		`id="local-kb-bar"`, `data-local-block`, `data-local-bar="1"`, `data-local-connect="1"`,
		`data-local-status="1"`, `Dossier local`,
		`id="kb-list"`, `id="kb-grid"`, `id="kb-table-rows"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("accueil sans ancrage local %q", want)
		}
	}
}

func TestHomeTagFilterMarksWorkspaceServerFilter(t *testing.T) {
	k := sampleKB(t, "KB1", "e", "n", "r", "cc_flow")
	html := renderedPage(t, PageAccueil("/", []kb.KB{k}, "cc_flow"))
	if !strings.Contains(html, `data-server-filter="1"`) {
		t.Errorf("le workspace doit marquer un filtre serveur actif (injection locale suspendue)")
	}
}

func TestCreateFormCarriesLocalToggle(t *testing.T) {
	html := renderedPage(t, PageKBCreate("/kb/new"))
	for _, want := range []string{
		`data-local-block`, `id="kb-local-save"`, `data-local-connect="1"`,
		`data-local-save="1"`, `data-local-status="1"`,
		`Enregistrer dans mon dossier local`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("formulaire de création sans %q", want)
		}
	}
}

func TestEditSharedFormHasNoLocalToggle(t *testing.T) {
	k := sampleKB(t, "KB1", "e", "n", "r", "sap")
	html := renderedPage(t, PageKBEdit("/kb/edit", k))
	if strings.Contains(html, `id="kb-local-save"`) || strings.Contains(html, `data-local-save="1"`) {
		t.Errorf("le formulaire d'édition partagée ne doit pas porter la bascule locale")
	}
}

func TestLocalLibraryAppContract(t *testing.T) {
	appJS := readAsset(t, "app.js")
	for _, want := range []string{
		`showDirectoryPicker`, `indexedDB`, `grz-local-kb`,
		`/kb/local/serialize`, `/kb/local/parse`, `/kb/local/render`,
		`data-local-entry`, `data-local-connect`, `data-local-save`,
		`data-server-filter`, `kb-local-save`,
		`removeEntry`, `createWritable`,
		`nodusOpenLocalEntry`, `nodusRefreshKB`,
	} {
		if !strings.Contains(appJS, want) {
			t.Errorf("app.js sans contrat local FSA %q", want)
		}
	}
	if strings.Contains(appJS, "window.confirm(") || strings.Contains(appJS, "window.alert(") {
		t.Errorf("app.js utilise un dialogue navigateur bloquant")
	}
	kbJS := readAsset(t, "kb.js")
	for _, want := range []string{"data-local-entry", "nodusOpenLocalEntry", "data-kb-open", "/kb/panel"} {
		if !strings.Contains(kbJS, want) {
			t.Errorf("kb.js sans %q", want)
		}
	}
}
