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

// TestNavbarCustomBrand : zone marque = logo constellation Nodus + wordmark
// « Nodus » seul (canon Nord : pas de sous-titre).
func TestNavbarCustomBrand(t *testing.T) {
	html := navbarHTML(t)

	if !strings.Contains(html, ">Nodus</") {
		t.Errorf("wordmark « Nodus » absent dans la zone marque:\n%s", html)
	}
	if strings.Contains(html, ">Kally</") {
		t.Errorf("ancien wordmark « Kally » encore présent")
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
	if !strings.Contains(html, "M12 8.75L15.25 12L12 15.25L8.75 12Z") {
		t.Errorf("nœud central en losange du logo Nodus absent")
	}
	if !strings.Contains(html, "M5.5 18.5V5.5L18.5 18.5V5.5") {
		t.Errorf("monogramme N en réseau du logo Nodus absent")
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
	if !strings.Contains(html, `width="32" height="32"`) {
		t.Errorf("logo Nodus non agrandi à 32 px")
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

// TestIsNavActive : état actif par rubrique — Journal couvre ses
// sous-routes, Accueil couvre les routes KB sauf le graphe (rubrique
// dédiée), Graphe reste exact.
func TestIsNavActive(t *testing.T) {
	cases := []struct {
		href    string
		current string
		want    bool
	}{
		{"/", "/", true},
		{"/", "/kb/detail", true},
		{"/", "/kb/search", true},
		{"/", "/kb/new", true},
		{"/", "/kb/new/quick", true},
		{"/", "/kb/edit", true},
		{"/", "/kb/graph", false},
		{"/", "/journal", false},
		{"/journal", "/journal", true},
		{"/journal", "/journal/2026-11-04", true},
		{"/journal", "/journal/search", true},
		{"/journal", "/journal/new", true},
		{"/journal", "/journalx", false},
		{"/journal", "/", false},
		{"/kb/graph", "/kb/graph", true},
		{"/kb/graph", "/kb/graph/extra", false},
		{"/kb/graph", "/kb/detail", false},
		{"/kb/graph", "/", false},
	}
	for _, tc := range cases {
		if got := isNavActive(tc.href, tc.current); got != tc.want {
			t.Errorf("isNavActive(%q, %q) = %v, want %v", tc.href, tc.current, got, tc.want)
		}
	}
}

// TestNavbarActiveStateOnSubroutes : l'item actif est conservé sur les
// sous-routes (desktop + mobile = 2 occurrences du soulignement).
func TestNavbarActiveStateOnSubroutes(t *testing.T) {
	items := []NavbarElements{
		{Label: "Accueil", Href: "/"},
		{Label: "Journal", Href: "/journal"},
		{Label: "Graphe", Href: "/kb/graph"},
	}
	cases := []struct {
		name     string
		current  string
		wantHref string
	}{
		{name: "journal daté", current: "/journal/2026-11-04", wantHref: "/journal"},
		{name: "recherche journal", current: "/journal/search", wantHref: "/journal"},
		{name: "détail KB", current: "/kb/detail", wantHref: "/"},
		{name: "recherche KB", current: "/kb/search", wantHref: "/"},
		{name: "création KB", current: "/kb/new", wantHref: "/"},
		{name: "édition KB", current: "/kb/edit", wantHref: "/"},
		{name: "graphe", current: "/kb/graph", wantHref: "/kb/graph"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			html := renderHTML(t, NavbarCustom(items, tc.current, NavbarPrimary{Label: "Créer une KB", Href: "/kb/new"}))
			if got := strings.Count(html, "after:bg-g-cyan"); got != 2 {
				t.Errorf("soulignement actif = %d occurrences, want 2 (desktop + mobile) :\n%s", got, html)
			}
			// Le lien attendu porte la classe active ; les autres non.
			activeLink := `<a href="` + tc.wantHref + `" class="relative py-2 text-g-hi font-medium`
			if !strings.Contains(html, activeLink) {
				t.Errorf("lien %q non marqué actif sur %q :\n%s", tc.wantHref, tc.current, html)
			}
		})
	}
}
