// Package journalfile définit le codec de fichier du journal (journal-<date>.md).
//
// Compatibilité totale : un jour d'une seule note simple (sans heure, type
// différent de note, ni KB liée) reste un fichier markdown brut, exactement
// comme avant l'arrivée des entrées structurées. Un jour enrichi porte un
// en-tête discret et des marqueurs HTML comment :
//
//	<!-- kally-journal:1 -->
//	<!-- kally-entry: {"time":"09:30","kind":"resolu","kb":"KB-0001"} -->
//	Contenu markdown libre
//
// Toute ligne utilisateur qui ressemble à un marqueur est échappée par un
// anté-backslash à l'écriture et restituée à la lecture. Un en-tête ou un
// marqueur corrompu retombe sur le format legacy en conservant le fichier
// brut : aucune donnée n'est perdue.
package journalfile

import (
	"encoding/json"
	"fmt"
	"strings"

	domainjournal "grz/internal/domain/journal"
)

const (
	journalHeader = "<!-- kally-journal:1 -->"
	entryPrefix   = "<!-- kally-entry: "
	entrySuffix   = " -->"
	markerPrefix  = "<!-- kally-"
)

type entryMeta struct {
	Time string `json:"time"`
	Kind string `json:"kind"`
	KB   string `json:"kb"`
}

// Serialize rend un jour au format canonique. Une journée legacy est écrite
// en markdown brut ; une journée enrichie utilise l'en-tête et les marqueurs
// d'entrée. Le résultat se relit exactement via Parse.
func Serialize(day domainjournal.Day) string {
	if day.Legacy() {
		return day.Items[0].Content
	}
	var sb strings.Builder
	sb.WriteString(journalHeader)
	sb.WriteByte('\n')
	for _, item := range day.Items {
		meta, err := json.Marshal(entryMeta{
			Time: item.Time,
			Kind: string(item.Kind),
			KB:   item.KBLink,
		})
		if err != nil {
			// entryMeta ne contient que des chaînes : l'erreur est impossible.
			continue
		}
		sb.WriteString(entryPrefix)
		sb.Write(meta)
		sb.WriteString(entrySuffix)
		sb.WriteByte('\n')
		sb.WriteString(escapeMarkerLines(item.Content))
		// Un saut de ligne sépare toujours l'entrée du marqueur suivant (ou
		// de la fin du fichier) ; Parse retire exactement ce saut ajouté.
		sb.WriteByte('\n')
	}
	return sb.String()
}

// Parse lit un fichier journal. Le contenu brut non structuré (ou structuré
// corrompu) est interprété comme une note legacy unique dont le contenu est
// le fichier entier, à l'identique.
func Parse(date, raw string) (domainjournal.Day, error) {
	if strings.TrimSpace(raw) == "" {
		return domainjournal.Day{}, domainjournal.ErrEmptyContent
	}

	first, rest, hasNewline := strings.Cut(raw, "\n")
	if hasNewline && strings.TrimSuffix(first, "\r") == journalHeader {
		if day, err := parseStructured(date, rest); err == nil {
			return day, nil
		}
	}

	return domainjournal.NewDay(date, []domainjournal.Item{{
		Kind:    domainjournal.KindNote,
		Content: raw,
	}})
}

func parseStructured(date, body string) (domainjournal.Day, error) {
	lines := strings.Split(body, "\n")
	items := []domainjournal.Item{}
	index := 0
	for index < len(lines) {
		// Une ligne vide finale après le dernier saut de ligne ajouté par
		// Serialize ne constitue pas un marqueur.
		if index == len(lines)-1 && lines[index] == "" {
			break
		}
		line := strings.TrimSuffix(lines[index], "\r")
		meta, ok := parseEntryMarker(line)
		if !ok {
			return domainjournal.Day{}, fmt.Errorf("journalfile: marqueur d'entrée attendu")
		}
		index++

		start := index
		for index < len(lines) && !isEntryMarkerLine(strings.TrimSuffix(lines[index], "\r")) {
			index++
		}
		contentLines := lines[start:index]
		atEOF := index >= len(lines)
		content := strings.Join(contentLines, "\n")
		// En fin de fichier, Serialize ajoute un saut de ligne après le
		// contenu : le split le matérialise par un élément vide final qu'il
		// faut retirer une seule fois. Avant un marqueur suivant, le saut de
		// ligne est déjà le séparateur de ligne : ne rien retirer préserve
		// exactement les fins de ligne du contenu.
		if atEOF {
			content = strings.TrimSuffix(content, "\n")
		}
		content = unescapeMarkerLines(content)

		item, err := domainjournal.NewItem(meta.Time, domainjournal.Kind(meta.Kind), meta.KB, content)
		if err != nil {
			return domainjournal.Day{}, err
		}
		items = append(items, item)
	}
	if len(items) == 0 {
		return domainjournal.Day{}, fmt.Errorf("journalfile: aucune entrée")
	}
	return domainjournal.NewDay(date, items)
}

func parseEntryMarker(line string) (entryMeta, bool) {
	if !strings.HasPrefix(line, entryPrefix) || !strings.HasSuffix(line, entrySuffix) {
		return entryMeta{}, false
	}
	payload := strings.TrimSuffix(strings.TrimPrefix(line, entryPrefix), entrySuffix)
	var meta entryMeta
	if err := json.Unmarshal([]byte(payload), &meta); err != nil {
		return entryMeta{}, false
	}
	return meta, true
}

func isEntryMarkerLine(line string) bool {
	_, ok := parseEntryMarker(line)
	return ok
}

func isMarkerLike(line string) bool {
	return strings.HasPrefix(strings.TrimLeft(line, `\`), markerPrefix)
}

func escapeMarkerLines(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if isMarkerLike(line) {
			lines[i] = `\` + line
		}
	}
	return strings.Join(lines, "\n")
}

func unescapeMarkerLines(content string) string {
	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, `\`) && isMarkerLike(line[1:]) {
			lines[i] = line[1:]
		}
	}
	return strings.Join(lines, "\n")
}
