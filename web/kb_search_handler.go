package web

import (
	"net/http"
	"strings"

	"grz/html/pages"
	"grz/internal/application/dto"
	domainkb "grz/internal/domain/kb"
)

// Search renders the full-text KB search page (GET /kb/search): query plus
// optional tag filter, all server-side so it works without JavaScript.
// Invalid tag filters are ignored rather than failing.
func (h *KBHandler) Search(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	criteria := dto.KBSearchCriteria{
		Query: strings.TrimSpace(query.Get("q")),
	}
	if tags := domainkb.NormalizeTagFilter(query["tag"]); len(tags) > 0 {
		criteria.Tag = tags[0]
	}
	page, err := h.app.Search(r.Context(), criteria)
	if err != nil {
		writeInternalError(w, err)
		return
	}
	renderNode(w, pages.PageKBSearch(r.URL.Path, page))
}
