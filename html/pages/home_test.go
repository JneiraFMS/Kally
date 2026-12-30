package pages

import (
	"strings"
	"testing"

	"grz/internal/application/dto"
	kb "grz/internal/domain/kb"
)

func TestPageAccueilSplitDefault(t *testing.T) {
	complete := sampleKB(t, "KB0103272", "Please enter Purchasing org", "Notes", "Résolution", "cc_flow", "mm")
	incomplete := sampleKB(t, "KB0103106", "PO is archived", "Pistes", "", "cc_flow")
	detail := dto.KBDetail{KB: complete, KnownIDs: []string{complete.ID, incomplete.ID}}
	html := renderedPage(t, PageAccueilWith("/", []kb.KB{complete, incomplete}, HomeOptions{InitialDetail: &detail}))

	for _, want := range []string{
		`id="kb-workspace"`, `data-kb-view="split"`,
		`id="kb-filter"`, `placeholder="Filtrer par ID, message, tag ou T-code…"`,
		`data-status-filter="all"`, `data-status-filter="complete"`, `data-status-filter="incomplete"`,
		`id="kb-sort"`, `>Plus récentes<`, `>Plus anciennes<`, `>Identifiant<`, `>Module<`, `>Titre<`,
		`data-view-target="split"`, `data-view-target="grid"`, `data-view-target="table"`,
		`id="kb-list"`, `id="kb-grid"`, `id="kb-table-rows"`, `class="kb-table"`,
		`data-sort-column="id"`, `data-sort-column="modified"`,
		`data-kb-open="KB0103272"`, `data-kb-open="KB0103106"`,
		`data-status="complete"`, `data-status="incomplete"`,
		`id="kb-panel"`, `data-kb-id="KB0103272"`, `Please enter Purchasing org`,
		`Recherche avancée`, `id="kb-reset"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("accueil sans %q", want)
		}
	}
	// 2 fiches -> une ligne de liste, une carte et une ligne de tableau par fiche.
	if got := strings.Count(html, `data-kb-open="KB0103272"`); got != 3 {
		t.Errorf("KB0103272 rendue %d fois (liste+carte+tableau attendus = 3)", got)
	}
	noNestedAnchors(t, html)
}

func TestPageAccueilStatusCountsAndMetadata(t *testing.T) {
	complete := sampleKB(t, "K1", "Erreur complète", "Notes", "Résolution", "cc_flow", "mm")
	incomplete := sampleKB(t, "K2", "Erreur incomplète", "Notes seules", "", "sap")
	html := renderedPage(t, PageAccueil("/", []kb.KB{complete, incomplete}))

	// Contrôle segmenté : 1 complète, 1 à compléter.
	if !strings.Contains(html, `data-status-filter="complete" aria-pressed="false"><span>Complètes</span><span class="seg-count tabular">1</span>`) {
		t.Errorf("compteur Complètes incorrect:\n%s", html)
	}
	if !strings.Contains(html, `data-status-filter="incomplete" aria-pressed="false"><span>À compléter</span><span class="seg-count tabular">1</span>`) {
		t.Errorf("compteur À compléter incorrect")
	}
	// Métadonnées en texte nu : module dérivé sans préfixe, état, date, mono.
	for _, want := range []string{`>MM<`, `>Complète<`, `>À compléter<`, `kb-state-complete`, `kb-state-incomplete`, `kb-meta-id`} {
		if !strings.Contains(html, want) {
			t.Errorf("accueil sans %q", want)
		}
	}
}

func TestPageAccueilTagFilterAndUntagged(t *testing.T) {
	a := sampleKB(t, "K1", "un", "n", "r", "cc_flow")
	_ = sampleKB(t, "K2", "deux", "n", "r", "sap")
	html := renderedPage(t, PageAccueilWith("/", []kb.KB{a}, HomeOptions{FilterTags: []string{"cc_flow"}}))
	for _, want := range []string{`data-server-filter="1"`, `tag : cc_flow`, `data-kb-open="K1"`} {
		if !strings.Contains(html, want) {
			t.Errorf("accueil filtré sans %q", want)
		}
	}
	// Le lien Réinitialiser est visible quand un filtre serveur est actif.
	if strings.Contains(html, `id="kb-reset"`) && strings.Contains(html, `data-kb-reset="1" hidden`) {
		t.Errorf("lien Réinitialiser masqué malgré un filtre serveur actif")
	}

	untagged := sampleKB(t, "K3", "sans tag", "n", "r")
	htmlUntagged := renderedPage(t, PageAccueilWith("/", []kb.KB{a, untagged}, HomeOptions{Untagged: true}))
	for _, want := range []string{`sans tag`, `data-kb-open="K3"`} {
		if !strings.Contains(htmlUntagged, want) {
			t.Errorf("vue Sans tag sans %q", want)
		}
	}
	if strings.Contains(htmlUntagged, `data-kb-open="K1"`) {
		t.Errorf("la fiche taguée ne doit pas apparaître dans Sans tag")
	}
}

func TestPageAccueilEmptyStates(t *testing.T) {
	html := renderedPage(t, PageAccueil("/", nil))
	for _, want := range []string{`Aucune KB enregistrée.`, `id="kb-empty"`, `href="/kb/new"`, `id="kb-workspace-host"`} {
		if !strings.Contains(html, want) {
			t.Errorf("état vide sans %q", want)
		}
	}
	if strings.Contains(html, `id="kb-filter"`) {
		t.Errorf("barre d'outils rendue sans aucune fiche")
	}

	filtered := renderedPage(t, PageAccueil("/", nil, "inconnu"))
	for _, want := range []string{`Aucune fiche pour « inconnu »`, `Réinitialiser les filtres`, `Nouvelle fiche`} {
		if !strings.Contains(filtered, want) {
			t.Errorf("état vide filtré sans %q", want)
		}
	}
}

func TestSearchTextAndCompleteness(t *testing.T) {
	k := sampleKB(t, "KB06644754", "Erreur de\nquantite négative", "notes", "résolution", "CC_Flow")
	k.TCodes = []string{"ME21N"}
	got := searchText(k)
	for _, want := range []string{"kb06644754", "erreur de", "cc_flow", "me21n"} {
		if !strings.Contains(got, want) {
			t.Errorf("searchText() = %q : %q manquant", got, want)
		}
	}
	if strings.Contains(got, "CC_Flow") || strings.Contains(got, "négative") {
		t.Errorf("searchText() = %q : doit être en minuscules et limiter l'erreur à sa 1re ligne", got)
	}
	if kb.IsComplete(sampleKB(t, "K2", "", "Notes", "", "x")) {
		t.Errorf("une fiche sans Erreur/Résolution remplies ne doit pas être complète")
	}
	if !kb.IsComplete(sampleKB(t, "K", "e", "n", "r")) {
		t.Errorf("fiche avec Erreur+Notes+Résolution doit être complète")
	}
}

func TestPageAccueilNoNestedAnchors(t *testing.T) {
	kbs := []kb.KB{
		sampleKB(t, "KB06644754", "e", "n", "r", "cc_flow"),
		sampleKB(t, "KB22547", "e2", "n", "r", "cc_flow", "quantite"),
	}
	noNestedAnchors(t, renderedPage(t, PageAccueil("/", kbs, "")))
	noNestedAnchors(t, renderedPage(t, PageAccueil("/", nil, "")))
}

func TestExcerptGuard(t *testing.T) {
	if got := excerpt("abcdefghij", 5); got != "abcde..." {
		t.Errorf("excerpt() = %q", got)
	}
	if got := excerpt("abc", 10); got != "abc" {
		t.Errorf("excerpt() court = %q", got)
	}
}
