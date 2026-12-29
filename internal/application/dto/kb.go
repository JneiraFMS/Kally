package dto

import (
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"
)

// KBInput is the application input used to create or update a knowledge base.
type KBInput struct {
	ID         string
	Erreur     string
	Notes      string
	Resolution string
	Tags       string
	// Métadonnées optionnelles de l'éditeur unifié (formats legacy
	// inchangés lorsqu'elles sont vides).
	Titre  string
	Module string
	TCodes string
	Link   string
}

// KBParsed is the set of fields of a .md file of the local user library
// (File System Access). It carries no ID: the identity comes from the file
// name of the file being read.
type KBParsed struct {
	Erreur     string
	Notes      string
	Resolution string
	Tags       []string
	Titre      string
	Module     string
	TCodes     []string
	Link       string
}

// KBDetail is the detail page data prepared by the application layer.
type KBDetail struct {
	KB domainkb.KB
	// Related are the KBs sharing at least one tag with KB.
	Related []domainkb.KB
	// Backlinks are the KBs citing KB with [[...]], sorted by ID.
	Backlinks []domainkb.KB
	// Neighbors are the KBs sharing a tag with KB or targeted by one of its
	// explicit [[...]] links (outgoing only), sorted by ID. Incoming links
	// stay in Backlinks, so the detail page never lists a KB twice.
	Neighbors []domainkb.KB
	// KnownIDs lists every existing KB ID, used by the presentation layer to
	// tell an existing wiki link from a missing one (missing links offer the
	// creation form).
	KnownIDs []string
	// JournalBacklinks are the journal entries citing KB (explicit KB link or
	// [[...]] wiki link), newest days first.
	JournalBacklinks []domainjournal.Backlink
	// Duplicates lists other KB IDs sharing the same symptom (normalized
	// first line of Erreur). Rendered as a discreet warning banner.
	Duplicates []string
}

// KBSearchCriteria describes a full-text knowledge-base search: free-text
// query (all terms required) and optional tag filter. Empty fields are not
// filtered.
type KBSearchCriteria struct {
	Query string
	Tag   string
}

// KBSearchPage is the dedicated KB search page data: echoed criteria,
// matching KB hits in repository order and known tags for the filter
// selector.
type KBSearchPage struct {
	Criteria  KBSearchCriteria
	Hits      []domainkb.Hit
	KnownTags []string
}

// JournalItemInput is one item of a journal day submitted by an inbound
// adapter: time (HH:MM, optional), kind, optional linked KB and free
// markdown content.
type JournalItemInput struct {
	Date    string
	Time    string
	Kind    domainjournal.Kind
	KBLink  string
	Content string
}

// JournalInput is the application input for a journal entry: a date
// (YYYY-MM-DD) plus free markdown content. When Items is non-nil, the input
// describes a structured multi-entry day (used by the multi-entry edit form);
// otherwise Content replaces the day with a single legacy note.
type JournalInput struct {
	Date    string
	Content string
	Items   []JournalItemInput
}

// JournalComposerDraft carries the inline composer values after a validation
// error so the typed content is not lost.
type JournalComposerDraft struct {
	Content string
	Kind    domainjournal.Kind
	KBLink  string
}

// JournalPage is the daily-journal page data (inspired by Logseq): days
// newest first, whether today's note exists yet, existing KB choices for the
// composer and known IDs for wiki-link resolution.
type JournalPage struct {
	// Today est la date du jour, ex. "2026-11-03".
	Today string
	// TodayExists signale que la note du jour a déjà été créée.
	TodayExists bool
	// Entries est la liste des jours du journal, les plus récents d'abord.
	Entries []domainjournal.Day
	// KnownIDs liste les IDs de KB existantes (sélecteur du composeur et
	// résolution des liens wiki).
	KnownIDs []string
	// ComposerError porte le message d'erreur du composeur (chaîne vide si
	// aucune erreur) ; Draft préserve la saisie.
	ComposerError string
	Draft         JournalComposerDraft
}

// JournalEntryPage is a single journal day page data with day navigation:
// Prev est le jour précédent (plus ancien), Next le jour suivant (plus
// récent) ; une valeur vide signale l'absence de voisin.
type JournalEntryPage struct {
	Entry    domainjournal.Day
	Prev     string
	Next     string
	KnownIDs []string
}

// JournalSearchCriteria describes a full-text journal search: free-text
// query (all terms required), optional kind filter and optional linked KB.
// Empty fields are not filtered.
type JournalSearchCriteria struct {
	Query string
	Kind  domainjournal.Kind
	KB    string
}

// JournalSearchPage is the dedicated search page data: echoed criteria,
// matching entries newest first and known KB IDs for the filter selector.
type JournalSearchPage struct {
	Criteria JournalSearchCriteria
	Hits     []domainjournal.Hit
	KnownIDs []string
}
