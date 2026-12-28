package elements

import (
	"strings"
	"testing"
)

// navbar.HTML : rendu de la navbar avec le CTA primaire du layout.
func navbarHTML(t *testing.T) string {
	t.Helper()
	return renderHTML(t, NavbarCustom(
		[]NavbarElements{
			{Label: "Accueil", Href: "/"},
			{Label: "Journal", Href: "/journal"},
			{Label: "Graphe", Href: "/kb/graph"},
		},
		"/",
		NavbarPrimary{Label: "Créer une KB", Href: "/kb/new"},
	))
}

// TestNavbarCustomThreeZones : la navbar est une barre 3 zones sur une
// seule ligne (h-16) : marque à gauche, navigation au centre, actions à
// droite (thème + CTA), le tout délimité par un filet bas fin.
func TestNavbarCustomThreeZones(t *testing.T) {
	html := navbarHTML(t)

	for _, want := range []string{"h-16", "items-center", "justify-between"} {
		if !strings.Contains(html, want) {
			t.Errorf("navbar sans classe %q (structure 3 zones sur une ligne)", want)
		}
	}
	if !strings.Contains(html, "w-full") && !strings.Contains(html, "mx-auto") {
		t.Errorf("navbar non pleine largeur avec conteneur centré")
	}
}

// TestNavbarCustomBrand : zone marque = logo constellation + wordmark
// « Kally » seul (canon Nord : pas de sous-titre).
func TestNavbarCustomBrand(t *testing.T) {
	html := navbarHTML(t)

	if !strings.Contains(html, ">Kally</") {
		t.Errorf("wordmark « Kally » absent dans la zone marque:\n%s", html)
	}
	if strings.Contains(html, "KNOWLEDGE BASE") {
		t.Errorf("sous-titre « KNOWLEDGE BASE » toujours présent (retiré par Nord)")
	}
}

// TestNavbarCustomLogoLink : le lien logo reste signé (aria-label, aria-
// hidden SVG, accueil) et garde sa cellule de largeur fixe — sa position
// ne bouge jamais d'une page à l'autre.
func TestNavbarCustomLogoLink(t *testing.T) {
	html := navbarHTML(t)

	if !strings.Contains(html, "<svg") {
		t.Errorf("navbar sans logo SVG:\n%s", html)
	}
	if !strings.Contains(html, `href="/"`) {
		t.Errorf("logo sans lien vers l'accueil")
	}
	if !strings.Contains(html, `aria-label="Accueil"`) {
		t.Errorf("lien-logo sans nom accessible")
	}
	if strings.Contains(html, ">KB</a>") {
		t.Errorf("wordmark texte « KB » toujours présent")
	}
	if !strings.Contains(html, "var(--g-accent)") {
		t.Errorf("nœud central du logo sans accent thématisé")
	}
	if !strings.Contains(html, `aria-hidden="true"`) {
		t.Errorf("logo SVG sans aria-hidden")
	}
	if strings.Contains(html, `w-10`) {
		t.Errorf("logo avec largeur fixe w-10 (pictogramme et wordmark doivent être serrés en gap-2.5)")
	}
	if !strings.Contains(html, "gap-2.5") {
		t.Errorf("marque sans espacement serré gap-2.5 entre pictogramme et wordmark")
	}
}

// TestNavbarCustomNavLinks : la navigation est textuelle, en fonte —
// item actif = filet fin thématisé sous le lien.
func TestNavbarCustomNavLinks(t *testing.T) {
	html := navbarHTML(t)

	if !strings.Contains(html, "Accueil") || !strings.Contains(html, "Journal") {
		t.Errorf("liens de navigation absents:\n%s", html)
	}
	// Lien actif (Accueil sur "/") : filet fin soulignant (g-cyan Nord)
	if !strings.Contains(html, "after:bg-g-cyan") {
		t.Errorf("item actif sans soulignement fin (after:bg-g-cyan)")
	}
	if !strings.Contains(html, `href="/journal"`) {
		t.Errorf("lien Journal sans href")
	}
}

// TestNavbarCustomActions : zone actions = bascule de thème (id stable
// câblé par le script du layout) + CTA primaire plein accent, libellé et
// cible injectés par le layout.
func TestNavbarCustomActions(t *testing.T) {
	html := navbarHTML(t)

	if !strings.Contains(html, `id="theme-toggle"`) {
		t.Errorf("bascule de thème absente (id theme-toggle)")
	}
	if !strings.Contains(html, `aria-label="Changer de thème"`) {
		t.Errorf("bascule de thème sans nom accessible")
	}
	if !strings.Contains(html, `href="/kb/new"`) {
		t.Errorf("CTA sans lien")
	}
	if !strings.Contains(html, "Créer une KB") {
		t.Errorf("CTA sans libellé")
	}
	if !strings.Contains(html, "bg-g-accent") {
		t.Errorf("CTA sans fond accent (bg-g-accent)")
	}
}

// TestNavbarCTAHoverKeepsAccentFill : le survol du CTA ne doit pas basculer
// sur g-cyan avec g-ink (contraste 2.05:1 en thème clair).
func TestNavbarCTAHoverKeepsAccentFill(t *testing.T) {
	html := navbarHTML(t)
	// Literal découpé : le scan Tailwind lit aussi les tests Go et garderait
	// la classe obsolète dans web/static/tailwind.css.
	obsolete := "hover:bg-g-" + "cyan"
	if strings.Contains(html, obsolete) {
		t.Errorf("CTA navbar : %s introduit g-ink sur g-cyan (2.05:1 en clair)", obsolete)
	}
	for _, want := range []string{"bg-g-accent", "text-g-ink"} {
		if !strings.Contains(html, want) {
			t.Errorf("CTA navbar sans %q", want)
		}
	}
}

// TestNavbarCustomNoCTA : un NavbarPrimary zéro ne rend aucun CTA — la
// navbar reste utilisable sans action de création (pages annexes).
func TestNavbarCustomNoCTA(t *testing.T) {
	html := renderHTML(t, NavbarCustom([]NavbarElements{{Label: "Accueil", Href: "/"}}, "/", NavbarPrimary{}))

	if strings.Contains(html, "Créer une KB") {
		t.Errorf("CTA rendu alors que NavbarPrimary est vide")
	}
}
