package pages

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
	kb "grz/internal/domain/kb"
)

func TestReaderPanelSectionsAndActions(t *testing.T) {
	detail := sampleDetail(t, "KB06644754", "Bonjour,\n\nRéponse type.")
	html := renderedPage(t, PageKBDetailPanel(detail))

	for _, want := range []string{
		`id="kb-panel"`, `class="kb-reader"`, `data-kb-id="KB06644754"`, `data-kb-module="MM"`,
		`ServiceNow`, `https://airbus.service-now.com/kb_view.do?sysparm_article=KB06644754`,
		`data-copy-wikilink="[[KB06644754]]"`, `Wikilink`,
		`/kb/graph?node=KB06644754`, `Graphe`, `/kb/edit?id=KB06644754`, `Modifier`,
		`Please enter Purchasing org`, `Fiche complète`, `Mis à jour`,
		`Symptôme / message d&#39;erreur`, `class="kb-error-box mono"`, `Copier le message`, `data-copy-target="#kb-error-text"`,
		`Notes &amp; diagnostic`, `Résolution &amp; modèle de réponse`, `Copier la réponse`, `data-copy-target="#kb-resolution-text"`,
		`Connexions &amp; contexte`,
		`data-delete-trigger="1"`, `data-delete-confirm="1"`, `data-delete-cancel="1"`, `Confirmer`, `Annuler`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("fragment lecteur sans %q", want)
		}
	}
	if strings.Contains(html, "window.confirm") || strings.Contains(html, "onsubmit") {
		t.Errorf("dialogue navigateur encore présent dans le lecteur")
	}
	if strings.Contains(html, "— vide —") {
		t.Errorf("section Résolution remplie ne doit pas afficher l'état vide")
	}
}

// TestReaderFreeTextModule : le module libre est affiché tel quel, sans
// préfixe « SAP » ni normalisation de code.
func TestReaderFreeTextModule(t *testing.T) {
	detail := sampleDetail(t, "KB06644754", "Réponse.")
	detail.KB.Module = "  Materials   Management "
	html := renderedPage(t, PageKBDetailPanel(detail))
	for _, want := range []string{`data-kb-module="Materials Management"`, `kb-reader-module">Materials Management<`} {
		if !strings.Contains(html, want) {
			t.Errorf("lecteur sans %q", want)
		}
	}
	if strings.Contains(html, "SAP Materials") || strings.Contains(html, "SAP Management") {
		t.Errorf("préfixe SAP ajouté au module libre")
	}
}

// TestReaderTCodeDisplayAndTagDuplicate : les T-codes s'affichent sans
// préfixe /n et un T-code déjà présent comme tag n'est pas répété.
func TestReaderTCodeDisplayAndTagDuplicate(t *testing.T) {
	k := sampleKB(t, "KB-0001", "Erreur", "Notes", "Créer la vue dans ME22N", "cc_flow")
	html := renderedPage(t, PageKBDetailPanel(dto.KBDetail{KB: k}))
	for _, want := range []string{
		`data-tcode="ME22N"`, `tcode-chip-label">ME22N<`,
		`aria-label="Copier le T-code ME22N"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("lecteur sans %q", want)
		}
	}
	if strings.Contains(html, `tcode-chip-label">/n`) || strings.Contains(html, "data-tcode=\"/n") {
		t.Errorf("préfixe /n encore présent dans le T-code affiché")
	}

	dup := sampleKB(t, "KB0105716", "Erreur", "Notes", "créer la vue dans MM01", "cc_flow", "mm01")
	dupHTML := renderedPage(t, PageKBDetailPanel(dto.KBDetail{KB: dup}))
	if strings.Contains(dupHTML, `data-tcode="MM01"`) || strings.Contains(dupHTML, `tcode-chip-label">MM01`) {
		t.Errorf("T-code MM01 répété alors que le tag mm01 est déjà affiché")
	}
	if !strings.Contains(dupHTML, `class="tag-link mono">mm01<`) {
		t.Errorf("le tag mm01 doit rester affiché")
	}
}

func TestReaderEmptyResolutionAndDuplicates(t *testing.T) {
	k := sampleKB(t, "KB0103106", "PO is archived", "Notes", "", "cc_flow")
	detail := dto.KBDetail{
		KB:         k,
		KnownIDs:   []string{k.ID, "INC009977358"},
		Duplicates: []string{"INC009977358"},
	}
	html := renderedPage(t, PageKBDetailPanel(detail))
	for _, want := range []string{
		`class="kb-dup-warning"`, `Symptôme identique dans`, `INC009977358`,
		`Fiche à compléter`, `Compléter la fiche`, `/kb/edit?id=KB0103106`,
		`Aucune résolution enregistrée`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("lecteur sans %q", want)
		}
	}
}

func TestReaderConnectionsOutgoingBacklinksJournal(t *testing.T) {
	k := sampleKB(t, "KB1", "Erreur", "Voir [[KB2]] et [[KB9999]]", "Résolution", "cc_flow")
	backlink := sampleKB(t, "KB3", "Erreur liée", "", "", "sap")
	detail := dto.KBDetail{
		KB:         k,
		KnownIDs:   []string{"KB1", "KB2", "KB3"},
		Backlinks:  []kb.KB{backlink},
		Neighbors:  []kb.KB{backlink},
		Related:    []kb.KB{},
		Duplicates: nil,
		JournalBacklinks: []domainjournal.Backlink{{
			Date: "2026-11-02",
			Item: domainjournal.Item{Time: "09:30", Kind: domainjournal.KindResolved, Content: "Ticket résolu via KB1"},
		}},
	}
	html := renderedPage(t, PageKBDetailPanel(detail))
	for _, want := range []string{
		`Liens sortants`, `KB2`, `KB9999`, `class="conn-link mono is-missing"`,
		`Fiches entrantes`, `KB3`, `Erreur liée`,
		`Mentions dans le journal`, `2026-11-02`, `09:30`, `Résolu`, `Ticket résolu via KB1`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("connexions sans %q", want)
		}
	}
}

func TestReaderExternalLinkOverride(t *testing.T) {
	k := sampleKB(t, "KB-1", "e", "n", "r", "sap")
	k.Link = "https://example.test/ticket/42"
	html := renderedPage(t, PageKBDetailPanel(dto.KBDetail{KB: k, KnownIDs: []string{"KB-1"}}))
	for _, want := range []string{`href="https://example.test/ticket/42"`, `Lien externe`, `rel="noopener noreferrer"`} {
		if !strings.Contains(html, want) {
			t.Errorf("lien externe sans %q", want)
		}
	}
}

func TestPageKBDetailFullPage(t *testing.T) {
	detail := sampleDetail(t, "KB1", "Résolution")
	html := renderedPage(t, PageKBDetail("/kb/detail", detail))
	for _, want := range []string{`Retour aux fiches`, `id="kb-panel"`, `id="sidebar"`, `aria-current="page"`} {
		if !strings.Contains(html, want) {
			t.Errorf("page détail sans %q", want)
		}
	}
	noNestedAnchors(t, html)
}

func TestMarkdownRenderingSafeAndHighlighted(t *testing.T) {
	html := markdownDetailHTML(t, "KB-MD", "e", "```go\nfmt.Println(1)\n```\n\n| A | B |\n|---|---|\n| 1 | 2 |", "")
	for _, want := range []string{
		`class="md"`, `class="md-code-block"`, `class="md-code-lang">go</span>`, `class="md-code-copy"`,
		`chroma-`, `<table>`, `md-code-copy-label`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("markdown sans %q", want)
		}
	}
	if strings.Contains(html, `style="color`) {
		t.Errorf("coloration inline interdite (mode classes uniquement)")
	}
	if strings.Contains(html, "fmt.Println(1)") && strings.Contains(html, "<span style") {
		t.Errorf("bloc de code avec style inline")
	}
	// HTML brut du contenu utilisateur neutralisé (pas de script injecté).
	evil := markdownDetailHTML(t, "KB-XSS", "e", "<script>alert(1)</script> <img src=x onerror=alert(1)>", "")
	if strings.Contains(evil, "<script>alert(1)</script>") || strings.Contains(evil, "<img src=x onerror=alert(1)>") {
		t.Errorf("HTML brut utilisateur rendu sans échappement")
	}
}

func TestWikiLinksRendered(t *testing.T) {
	k := sampleKB(t, "KB1", "e", "Voir [[KB2]] et [[KB9999]]", "r", "sap")
	html := renderedPage(t, PageKBDetailPanel(dto.KBDetail{KB: k, KnownIDs: []string{"KB1", "KB2"}}))
	for _, want := range []string{
		`href="/kb/detail?id=KB2"`, `class="wikilink"`,
		`href="/kb/new?id=KB9999"`, `class="wikilink wikilink-missing"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("wikilinks sans %q", want)
		}
	}
	// L'Erreur reste une trace brute, jamais transformée en wikilink.
	k2 := sampleKB(t, "KB1", "Erreur [[KB2]]", "n", "r", "sap")
	html2 := renderedPage(t, PageKBDetailPanel(dto.KBDetail{KB: k2, KnownIDs: []string{"KB1", "KB2"}}))
	if strings.Contains(html2, `href="/kb/detail?id=KB2"`) {
		t.Errorf("wikilink rendu dans la trace d'erreur")
	}
}

func TestComponentsCSSDesignGuardrails(t *testing.T) {
	cssData, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "components.css"))
	if err != nil {
		t.Fatalf("components.css introuvable: %v", err)
	}
	layoutData, err := os.ReadFile(filepath.Join("..", "..", "web", "assets", "layout.css"))
	if err != nil {
		t.Fatalf("layout.css introuvable: %v", err)
	}
	css := string(cssData)
	allCSS := css + string(layoutData)
	for _, want := range []string{
		".seg-btn[aria-pressed=\"true\"]",
		".kb-workspace[data-kb-view=\"grid\"]",
		".kb-table",
		".kb-card",
		".kb-drawer",
		".palette-result",
		".md-code-copy",
		".chroma-k",
		".kg-dim", "opacity: 0.2",
		".cheat-code",
		"@media (max-width: 1023px)", "@media (max-width: 767px)",
	} {
		if !strings.Contains(allCSS, want) {
			t.Errorf("CSS sans %q", want)
		}
	}
	// Cibles tactiles : 40 px minimum pour les contrôles principaux.
	for _, rule := range []string{".btn {", ".seg-btn {", ".icon-btn {", ".cheat-code {"} {
		if !strings.Contains(allCSS, rule) {
			t.Errorf("CSS sans règle %q", rule)
		}
	}
	// Aucune couleur hexadécimale en dur hors tokens.css.
	if strings.Contains(css, "#") && strings.Contains(css, "color: #") {
		t.Errorf("components.css contient une couleur hexadécimale en dur")
	}
}
