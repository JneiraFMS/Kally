package web

import (
	"encoding/json"
	"log"
	"net/http"
	"time"

	"grz/html/pages"
	"grz/internal/application/ports/inbound"
	domainkb "grz/internal/domain/kb"
)

// SidebarHandler serves the lightweight JSON payload consumed by app.js to
// fill the sidebar counters, tag shortcuts and the command palette (KB
// search + copy response). The HTML shell stays fully functional without it.
type SidebarHandler struct {
	kbs     inbound.KBApplication
	journal inbound.JournalApplication
}

// NewSidebarHandler injects the application ports used for navigation data.
func NewSidebarHandler(kbs inbound.KBApplication, journal inbound.JournalApplication) *SidebarHandler {
	return &SidebarHandler{kbs: kbs, journal: journal}
}

type sidebarTag struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

type sidebarKB struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Complete  bool   `json:"complete"`
	Response  string `json:"response,omitempty"`
	UpdatedAt string `json:"updatedAt,omitempty"`
}

type sidebarPayload struct {
	KBCount       int          `json:"kbCount"`
	JournalCount  int          `json:"journalCount"`
	UntaggedCount int          `json:"untaggedCount"`
	Tags          []sidebarTag `json:"tags"`
	KBs           []sidebarKB  `json:"kbs"`
}

// Data answers GET /api/sidebar.
func (h *SidebarHandler) Data(w http.ResponseWriter, r *http.Request) {
	payload := sidebarPayload{Tags: []sidebarTag{}, KBs: []sidebarKB{}}
	items, err := h.kbs.List(r.Context())
	if err != nil {
		writeInternalError(w, err)
		return
	}
	payload.KBCount = len(items)
	for _, stat := range domainkb.TagStats(items) {
		payload.Tags = append(payload.Tags, sidebarTag{Name: stat.Name, Count: stat.Count})
	}
	for _, item := range items {
		if len(item.Tags) == 0 {
			payload.UntaggedCount++
		}
		entry := sidebarKB{
			ID:       item.ID,
			Title:    pages.CardTitleFor(item),
			Complete: domainkb.IsComplete(item),
			Response: item.Resolution,
		}
		if !item.Modified.IsZero() {
			entry.UpdatedAt = item.Modified.Format("2006-01-02")
		}
		payload.KBs = append(payload.KBs, entry)
	}
	if page, pageErr := h.journal.Page(r.Context(), time.Now().Format("2006-01-02")); pageErr == nil {
		payload.JournalCount = len(page.Entries)
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		log.Printf("encode sidebar payload: %v", err)
	}
}
