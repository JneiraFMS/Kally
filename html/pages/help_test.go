package pages

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// webpDimensions lit la largeur et la hauteur réelles d'un fichier WebP
// (chunks VP8, VP8L ou VP8X) pour confronter les dimensions déclarées dans
// helpShots au contenu embarqué.
func webpDimensions(data []byte) (width, height int, ok bool) {
	if len(data) < 30 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
		return 0, 0, false
	}
	switch string(data[12:16]) {
	case "VP8 ":
		return int(binary.LittleEndian.Uint16(data[26:28]) & 0x3FFF),
			int(binary.LittleEndian.Uint16(data[28:30]) & 0x3FFF), true
	case "VP8L":
		if data[20] != 0x2F {
			return 0, 0, false
		}
		bits := binary.LittleEndian.Uint32(data[21:25])
		return int(bits&0x3FFF) + 1, int((bits>>14)&0x3FFF) + 1, true
	case "VP8X":
		w := int(data[24]) | int(data[25])<<8 | int(data[26])<<16
		h := int(data[27]) | int(data[28])<<8 | int(data[29])<<16
		return w + 1, h + 1, true
	default:
		return 0, 0, false
	}
}

var (
	helpSectionIDPattern = regexp.MustCompile(`<section[^>]*\bid="([^"]+)"`)
	helpTOCLinkPattern   = regexp.MustCompile(`href="#([^"]+)"`)
	helpImgTagPattern    = regexp.MustCompile(`<img\b[^>]*>`)
	helpAttrPattern      = func(name string) *regexp.Regexp {
		return regexp.MustCompile(name + `="([^"]*)"`)
	}
)

func helpAttr(tag, name string) string {
	if m := helpAttrPattern(name).FindStringSubmatch(tag); len(m) == 2 {
		return m[1]
	}
	return ""
}

// TestPageHelpStructureAndTOC : la page expose un titre, un sommaire dont
// chaque ancre cible une section existante (et réciproquement), et les
// sections attendues du guide.
func TestPageHelpStructureAndTOC(t *testing.T) {
	html := renderedPage(t, PageHelp("/aide"))
	for _, want := range []string{
		`<title>Aide</title>`,
		`<h1>Aide</h1>`,
		`id="help-toc"`,
		`aria-label="Sommaire de l&#39;aide"`,
		`décembre 2026`,
		`href="/aide" class="nav-item" aria-current="page"`,
		`Ouvrir cette page d&#39;aide`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page d'aide sans %q", want)
		}
	}

	sectionIDs := helpSectionIDPattern.FindAllStringSubmatch(html, -1)
	if len(sectionIDs) < 9 {
		t.Fatalf("sections de l'aide = %d, want au moins 9", len(sectionIDs))
	}
	navStart := strings.Index(html, `id="help-toc"`)
	navEnd := strings.Index(html[navStart:], "</nav>")
	if navStart < 0 || navEnd < 0 {
		t.Fatalf("sommaire de l'aide introuvable")
	}
	navHTML := html[navStart : navStart+navEnd]
	tocLinks := helpTOCLinkPattern.FindAllStringSubmatch(navHTML, -1)
	if len(tocLinks) != len(sectionIDs) {
		t.Fatalf("liens du sommaire = %d, sections = %d", len(tocLinks), len(sectionIDs))
	}
	sectionSet := map[string]bool{}
	for _, m := range sectionIDs {
		sectionSet[m[1]] = true
		if !strings.Contains(html, `id="`+m[1]+`-title"`) {
			t.Errorf("section %q sans titre ancré %s-title", m[1], m[1])
		}
	}
	for _, m := range tocLinks {
		if !sectionSet[m[1]] {
			t.Errorf("lien du sommaire #%s sans section correspondante", m[1])
		}
	}

	for _, title := range []string{
		"Prise en main", "Parcourir les fiches KB", "Lire une fiche", "Créer et modifier",
		"Liens wiki et graphe", "Le journal", "Rechercher", "Aide-mémoire SAP",
		"Bibliothèque locale", "Raccourcis clavier",
	} {
		if !strings.Contains(html, `<h2 id="`) || !strings.Contains(html, ">"+title+"</h2>") {
			t.Errorf("section %q absente de l'aide", title)
		}
	}
	noNestedAnchors(t, html)
}

// TestPageHelpFiguresAndEmbeddedAssets : chaque <img> porte un alt non vide,
// des dimensions, le lazy loading, et pointe vers un WebP réellement présent
// dans web/assets/help/. Toute capture présente doit être référencée.
func TestPageHelpFiguresAndEmbeddedAssets(t *testing.T) {
	html := renderedPage(t, PageHelp("/aide"))
	tags := helpImgTagPattern.FindAllString(html, -1)
	if len(tags) < 9 {
		t.Fatalf("captures de l'aide = %d, want au moins 9", len(tags))
	}
	referenced := map[string]bool{}
	for _, tag := range tags {
		alt := helpAttr(tag, "alt")
		if strings.TrimSpace(alt) == "" {
			t.Errorf("capture sans alt : %s", tag)
		}
		src := helpAttr(tag, "src")
		prefix := "/assets/help/"
		suffix := ".webp?v=" + helpAssetVersion
		if !strings.HasPrefix(src, prefix) || !strings.HasSuffix(src, suffix) {
			t.Errorf("src de capture inattendu : %q", src)
			continue
		}
		name := strings.TrimSuffix(strings.TrimPrefix(src, prefix), suffix)
		referenced[name] = true
		if helpAttr(tag, "loading") != "lazy" {
			t.Errorf("capture %s sans loading=lazy", name)
		}
		if helpAttr(tag, "width") == "" || helpAttr(tag, "height") == "" {
			t.Errorf("capture %s sans width/height", name)
		}
	}

	dir := filepath.Join("..", "..", "web", "assets", "help")
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("dossier des captures introuvable %s : %v", dir, err)
	}
	onDisk := map[string]bool{}
	var total int64
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".webp") {
			continue
		}
		onDisk[strings.TrimSuffix(entry.Name(), ".webp")] = true
		path := filepath.Join(dir, entry.Name())
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			t.Errorf("lecture %s : %v", entry.Name(), readErr)
			continue
		}
		total += int64(len(data))
		if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WEBP" {
			t.Errorf("%s n'est pas un fichier WebP valide", entry.Name())
		}
		name := strings.TrimSuffix(entry.Name(), ".webp")
		w, h, ok := webpDimensions(data)
		if !ok {
			t.Errorf("%s : dimensions WebP illisibles", entry.Name())
		} else if shot, declared := helpShots[name]; declared && (w != shot.Width || h != shot.Height) {
			t.Errorf("%s : dimensions réelles %dx%d, déclarées %dx%d", entry.Name(), w, h, shot.Width, shot.Height)
		}
		if len(data) > 400*1024 {
			t.Errorf("%s pèse %d octets (> 400 Kio)", entry.Name(), len(data))
		}
	}
	for name := range referenced {
		if !onDisk[name] {
			t.Errorf("capture référencée %q absente de %s", name, dir)
		}
	}
	for name := range onDisk {
		if !referenced[name] {
			t.Errorf("capture %q présente dans %s mais non référencée par l'aide", name, dir)
		}
	}
	if total > 2*1024*1024 {
		t.Errorf("poids total des captures = %d octets (> 2 Mio)", total)
	}
}

// TestPageHelpEveryShotDeclared : toute figure du contenu doit résoudre sa
// clé dans helpShots (sinon elle disparaît silencieusement).
func TestPageHelpEveryShotDeclared(t *testing.T) {
	html := renderedPage(t, PageHelp("/aide"))
	for key, shot := range helpShots {
		if shot.Name != key || shot.Width <= 0 || shot.Height <= 0 {
			t.Errorf("métadonnées de capture incohérentes pour %q : %+v", key, shot)
		}
		if strings.TrimSpace(shot.Alt) == "" || strings.TrimSpace(shot.Caption) == "" {
			t.Errorf("capture %q sans alt ni légende", key)
		}
		if !strings.Contains(html, `/assets/help/`+shot.Name+`.webp`) {
			t.Errorf("capture déclarée %q non rendue dans la page", key)
		}
	}
}
