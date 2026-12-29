// Package kbfile définit le format de fichier Markdown d'une KB
// (`# ID`, front matter `tags:`, sections `## Erreur` / `## Notes` /
// `## Résolution`). C'est le codec unique partagé par le dépôt de
// persistance serveur (adapters/outbound/persistence) et les cas d'usage
// de la bibliothèque locale (File System Access) : aucune réimplémentation
// client ne peut dériver du format canonique.
package kbfile

import (
	"fmt"
	"strings"

	domainkb "grz/internal/domain/kb"
)

// Serialize rend une KB dans le format fichier canonique.
func Serialize(item domainkb.KB) string {
	var sb strings.Builder
	front := frontMatterLines(item)
	if len(front) > 0 {
		sb.WriteString("---\n")
		sb.WriteString(strings.Join(front, "\n"))
		sb.WriteString("\n---\n\n")
	}
	fmt.Fprintf(&sb, "# %s\n\n## Erreur\n%s\n\n## Notes\n%s\n\n## Résolution\n%s\n",
		item.ID,
		escapeUserHeadings(item.Erreur),
		escapeUserHeadings(item.Notes),
		escapeUserHeadings(item.Resolution))
	return sb.String()
}

// frontMatterLines rend les lignes du front matter : `tags` puis les
// métadonnées optionnelles (titre, module, tcodes, link) seulement
// lorsqu'elles sont renseignées. Une fiche historique n'écrit donc que
// `tags`, à l'octet près.
func frontMatterLines(item domainkb.KB) []string {
	var lines []string
	if len(item.Tags) > 0 {
		lines = append(lines, "tags: ["+strings.Join(item.Tags, ", ")+"]")
	}
	if value := oneLine(item.Titre); value != "" {
		lines = append(lines, "titre: "+value)
	}
	if value := oneLine(item.Module); value != "" {
		lines = append(lines, "module: "+value)
	}
	if len(item.TCodes) > 0 {
		lines = append(lines, "tcodes: "+oneLine(strings.Join(item.TCodes, ", ")))
	}
	if value := oneLine(item.Link); value != "" {
		lines = append(lines, "link: "+value)
	}
	return lines
}

// oneLine neutralise les retours à la ligne dans une valeur de front matter
// (une métadonnée de formulaire reste mono-ligne).
func oneLine(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

// Parse lit un contenu Markdown en KB. L'identifiant vient du nom de
// fichier (le `# ID` du corps n'est jamais une source de vérité) et une
// heure de modification éventuelle reste hors codec (stat du fichier).
func Parse(id, raw string) domainkb.KB {
	item := domainkb.KB{ID: id}
	body, fields := parseFrontMatter(raw)
	item.Tags = parseTags(fields["tags"])
	item.Titre = fields["titre"]
	item.Module = fields["module"]
	item.Link = fields["link"]
	if rawCodes := strings.TrimSpace(fields["tcodes"]); rawCodes != "" {
		for _, code := range strings.Split(rawCodes, ",") {
			if code = strings.TrimSpace(code); code != "" {
				item.TCodes = append(item.TCodes, code)
			}
		}
	}

	var section string
	var hasSection bool
	var hasLine bool
	var content strings.Builder
	flush := func() {
		if !hasSection {
			return
		}
		// Les headings utilisateur (échappées à l'écriture) reviennent
		// telles quelles ; une section inconnue reste ignorée, mais elle
		// ne peut plus être introduite par du contenu utilisateur.
		text := unescapeUserHeadings(strings.Trim(content.String(), "\n"))
		switch section {
		case "Erreur":
			item.Erreur = text
		case "Notes":
			item.Notes = text
		case "Résolution":
			item.Resolution = text
		}
		content.Reset()
		hasLine = false
	}
	for {
		line, rest, more := strings.Cut(body, "\n")
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "## ") {
			flush()
			section = strings.TrimPrefix(trimmed, "## ")
			hasSection = true
		} else if hasSection {
			if hasLine {
				content.WriteByte('\n')
			}
			content.WriteString(line)
			hasLine = true
		}
		if !more {
			break
		}
		body = rest
	}
	flush()
	return item
}

// escapeUserHeadings neutralise le contenu utilisateur qui commence une
// ligne par « ## » : ce préfixe délimite les sections propres du fichier,
// une heading saisie dans un champ éclatait donc la section propriétaire et
// faisait perdre tout ce qui la suivait. Un anté-backslash invalide la
// frontière (et constitue un échappement de heading markdown valide) ;
// unescapeUserHeadings restitue le contenu à la lecture. Une ligne isolée
// `\## …` littéralement saisie par l'utilisateur s'affiche comme « ## … » :
// nuance acceptée, aucun contenu n'est perdu dans le round-trip.
func escapeUserHeadings(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "## ") {
			lines[i] = "\\" + line
		}
	}
	return strings.Join(lines, "\n")
}

// unescapeUserHeadings restitue les headings utilisateur échappées à
// l'écriture (voir escapeUserHeadings).
func unescapeUserHeadings(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "\\## ") {
			lines[i] = line[1:]
		}
	}
	return strings.Join(lines, "\n")
}

// parseFrontMatter extrait le bloc `--- ... ---` initial et ses champs
// `clé: valeur` (tags, titre, module, tcodes, link). Sans bloc valide, le
// contenu brut est retourné inchangé (format legacy).
func parseFrontMatter(raw string) (body string, fields map[string]string) {
	fields = map[string]string{}
	if !strings.HasPrefix(raw, "---\n") {
		return raw, fields
	}
	rest := raw[4:]
	for {
		line, next, more := strings.Cut(rest, "\n")
		if !more {
			return raw, map[string]string{}
		}
		if line == "---" {
			return next, fields
		}
		key, value, ok := strings.Cut(strings.TrimSpace(line), ":")
		if ok {
			fields[strings.ToLower(strings.TrimSpace(key))] = strings.TrimSpace(value)
		}
		rest = next
	}
}

// parseTags retourne les tags d'une valeur `[a, b]` (ou `a, b`).
func parseTags(raw string) []string {
	raw = strings.TrimSpace(raw)
	raw = strings.TrimPrefix(raw, "[")
	raw = strings.TrimSuffix(raw, "]")
	var tags []string
	for _, tag := range strings.Split(raw, ",") {
		if tag = strings.TrimSpace(tag); tag != "" {
			tags = append(tags, tag)
		}
	}
	return tags
}
