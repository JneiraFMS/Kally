package web

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"grz/html/pages"
	"grz/internal/application"
	"grz/internal/application/dto"
	"grz/internal/application/ports/inbound"
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"

	"maragu.dev/gomponents"
	. "maragu.dev/gomponents/html"
)

// JournalHandler is the inbound HTTP adapter for the daily-journal
// use cases (Logseq-inspired: free markdown notes enriched with time,
// type, linked KB and multiple entries per day).
type JournalHandler struct {
	app inbound.JournalApplication
}

// NewJournalHandler injects the application port into the HTTP adapter.
func NewJournalHandler(app inbound.JournalApplication) *JournalHandler {
	return &JournalHandler{app: app}
}

// Page displays the journal: the note of the day (creatable in one click
// or openable when it exists), the inline composer, then the entries newest
// first.
func (h *JournalHandler) Page(w http.ResponseWriter, r *http.Request) {
	page, err := h.app.Page(r.Context(), journalToday())
	if err != nil {
		writeInternalError(w, err)
		return
	}
	renderNode(w, pages.PageJournal(r.URL.Path, page))
}

// journalToday fournit la date du calendrier local (l'application reste
// déterministe : la date vient de l'adapter, vive Logseq).
func journalToday() string {
	return time.Now().Format(domainjournal.DateLayout)
}

// journalNowTime fournit l'heure locale de l'entrée ajoutée par le
// composeur (HH:MM) : le use case reste déterministe.
func journalNowTime() string {
	return time.Now().Format("15:04")
}

// ShowNewForm displays the journal-entry form, the date defaulting to
// today (a valid ?date= pre-fills an older day, to catch up on the journal).
func (h *JournalHandler) ShowNewForm(w http.ResponseWriter, r *http.Request) {
	valeurs := map[string]string{"date": journalToday()}
	if date := r.URL.Query().Get("date"); domainjournal.ValidateDate(date) == nil {
		valeurs["date"] = date
	}
	renderNode(w, pages.PageJournalCreateWith(r.URL.Path, pages.FormulaireJournal{Valeurs: valeurs}))
}

// Create validates and persists a new journal entry, rejecting to cover
// an already-written day (:409). After success, both flows return to the
// journal page — the Logseq flow: the writing is on the day-to-day board.
func (h *JournalHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	_, err := h.app.Create(r.Context(), journalInputFromRequest(r))
	if err != nil {
		switch {
		case errors.Is(err, application.ErrAlreadyExists):
			date := strings.TrimSpace(r.FormValue("date"))
			message := journalDuplicateMessage(date)
			respondFormError(w, r, http.StatusConflict, message,
				pages.PageJournalCreateWith(r.URL.Path, pages.FormulaireJournal{Valeurs: journalFormValues(r), Message: message}))
		case errors.Is(err, domainjournal.ErrInvalidDate), errors.Is(err, domainjournal.ErrEmptyContent):
			message := journalValidationMessage(err)
			respondFormError(w, r, http.StatusBadRequest, message,
				pages.PageJournalCreateWith(r.URL.Path, pages.FormulaireJournal{Valeurs: journalFormValues(r), Message: message}))
		default:
			writeInternalError(w, err)
		}
		return
	}
	redirectTo(w, r, "/journal")
}

// AddEntry appends an entry to today's journal day from the inline composer
// (POST /journal/entry): the hour comes from the server clock. On validation
// error the journal page is re-rendered with the draft preserved.
func (h *JournalHandler) AddEntry(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	input := dto.JournalItemInput{
		Date:    journalToday(),
		Time:    journalNowTime(),
		Kind:    domainjournal.Kind(r.FormValue("kind")),
		KBLink:  r.FormValue("kb"),
		Content: r.FormValue("content"),
	}
	if _, err := h.app.AddItem(r.Context(), input); err != nil {
		if !journalValidationError(err) {
			writeInternalError(w, err)
			return
		}
		page, pageErr := h.app.Page(r.Context(), input.Date)
		if pageErr != nil {
			writeInternalError(w, pageErr)
			return
		}
		page.ComposerError = journalValidationText(err)
		page.Draft = dto.JournalComposerDraft{
			Content: input.Content,
			Kind:    input.Kind,
			KBLink:  input.KBLink,
		}
		respondFormError(w, r, http.StatusBadRequest,
			errorMessage(page.ComposerError),
			pages.PageJournal(r.URL.Path, page))
		return
	}
	redirectTo(w, r, "/journal")
}

// Search renders the full-text journal search page (GET /journal/search):
// query plus optional kind and linked-KB filters, all server-side so it
// works without JavaScript. Invalid filters are ignored rather than failing.
func (h *JournalHandler) Search(w http.ResponseWriter, r *http.Request) {
	page, err := h.app.Search(r.Context(), journalSearchCriteria(r))
	if err != nil {
		writeInternalError(w, err)
		return
	}
	renderNode(w, pages.PageJournalSearch(r.URL.Path, page))
}

// journalSearchCriteria décode les critères de recherche depuis la query :
// q (terme libre), kind (type valide sinon ignoré) et kb (ID valide sinon
// ignoré).
func journalSearchCriteria(r *http.Request) dto.JournalSearchCriteria {
	query := r.URL.Query()
	criteria := dto.JournalSearchCriteria{
		Query: strings.TrimSpace(query.Get("q")),
		Kind:  domainjournal.Kind(strings.TrimSpace(query.Get("kind"))),
		KB:    strings.TrimSpace(query.Get("kb")),
	}
	if criteria.Kind != "" {
		if _, err := domainjournal.NormalizeKind(criteria.Kind); err != nil {
			criteria.Kind = ""
		}
	}
	if criteria.KB != "" && domainkb.ValidateID(criteria.KB) != nil {
		criteria.KB = ""
	}
	return criteria
}

// ShowEntry displays a journal day as a free note (markdown), with day
// navigation (previous/next) and edit/delete actions.
func (h *JournalHandler) ShowEntry(w http.ResponseWriter, r *http.Request) {
	page, err := h.app.Entry(r.Context(), r.PathValue("date"))
	if err != nil {
		switch {
		case errors.Is(err, domainjournal.ErrNotFound):
			date := r.PathValue("date")
			writeMessage(w, http.StatusNotFound, errorMessage(fmt.Sprintf("Entrée de journal %q introuvable", date)))
		default:
			writeInternalError(w, err)
		}
		return
	}
	renderNode(w, pages.PageJournalEntry(r.URL.Path, page))
}

// ShowEditForm displays the pre-filled edit form: legacy single note or
// structured multi-entry form (time, kind, linked KB, content per item).
func (h *JournalHandler) ShowEditForm(w http.ResponseWriter, r *http.Request) {
	page, err := h.app.Entry(r.Context(), r.PathValue("date"))
	if err != nil {
		switch {
		case errors.Is(err, domainjournal.ErrNotFound):
			writeMessage(w, http.StatusNotFound, errorMessage(fmt.Sprintf("Entrée de journal %q introuvable", r.PathValue("date"))))
		default:
			writeInternalError(w, err)
		}
		return
	}
	renderNode(w, pages.PageJournalEdit(r.URL.Path, page.Entry, page.KnownIDs...))
}

// UpdateEntry validates and saves the edited content of an entry day.
func (h *JournalHandler) UpdateEntry(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	day, err := h.app.Update(r.Context(), journalInputFromRequest(r))
	if err != nil {
		if !journalValidationError(err) {
			writeInternalError(w, err)
			return
		}
		message := journalValidationMessage(err)
		form := pages.FormulaireJournal{Valeurs: journalFormValues(r), Message: message}
		date := strings.TrimSpace(r.FormValue("date"))
		var page gomponents.Node
		if r.FormValue("structured") == "1" {
			page = pages.PageJournalEditStructuredWith(r.URL.Path, date, journalItemCount(r), form)
		} else {
			page = pages.PageJournalEditWith(r.URL.Path, date, form)
		}
		respondFormError(w, r, http.StatusBadRequest, message, page)
		return
	}
	redirectTo(w, r, "/journal/"+url.PathEscape(day.Date))
}

// Delete removes an entry by date, then returns to the journal page.
func (h *JournalHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !parseForm(w, r) {
		return
	}
	date := r.FormValue("date")
	if err := h.app.Delete(r.Context(), date); err != nil {
		switch {
		case errors.Is(err, domainjournal.ErrNotFound):
			writeMessage(w, http.StatusNotFound, errorMessage(fmt.Sprintf("Entrée de journal %q introuvable", date)))
		default:
			writeInternalError(w, err)
		}
		return
	}
	redirectTo(w, r, "/journal")
}

func journalItemCount(r *http.Request) int {
	count, err := strconv.Atoi(r.FormValue("item_count"))
	if err != nil || count < 0 {
		return 0
	}
	return count
}

// journalFormValues collecte les valeurs saisies, indexées par name du
// champ, pour ré-afficher le formulaire sans perdre la saisie (legacy ou
// structuré multi-entrées).
func journalFormValues(r *http.Request) map[string]string {
	valeurs := map[string]string{
		"date":    r.FormValue("date"),
		"content": r.FormValue("content"),
	}
	if r.FormValue("structured") != "1" {
		return valeurs
	}
	count := journalItemCount(r)
	for i := 0; i < count; i++ {
		prefix := "item_" + strconv.Itoa(i) + "_"
		for _, suffix := range []string{"time", "kind", "kb", "content"} {
			valeurs[prefix+suffix] = r.FormValue(prefix + suffix)
		}
	}
	return valeurs
}

// journalDuplicateMessage annonce qu'un jour est déjà écrit, avec un lien
// vers la note existante (entrée de la logique : jamais un état 409 muet).
func journalDuplicateMessage(date string) gomponents.Node {
	return Span(Class("text-g-negative-text font-semibold"),
		gomponents.Text("Une note existe déjà pour le "+date+". "),
		A(Href("/journal/"+url.QueryEscape(date)),
			Class("text-g-accent-text underline"),
			gomponents.Text("Ouvrir cette note ?"),
		),
	)
}

func journalValidationError(err error) bool {
	return errors.Is(err, domainjournal.ErrInvalidDate) ||
		errors.Is(err, domainjournal.ErrEmptyContent) ||
		errors.Is(err, domainjournal.ErrInvalidTime) ||
		errors.Is(err, domainjournal.ErrInvalidKind) ||
		errors.Is(err, domainjournal.ErrInvalidKBLink)
}

// journalValidationText décrit l'erreur de validation en clair (message
// partagé par le formulaire et le composeur).
func journalValidationText(err error) string {
	switch {
	case errors.Is(err, domainjournal.ErrInvalidDate):
		return "Données invalides : date du journal invalide (format attendu AAAA-MM-JJ)."
	case errors.Is(err, domainjournal.ErrInvalidTime):
		return "Données invalides : heure invalide (format attendu HH:MM)."
	case errors.Is(err, domainjournal.ErrInvalidKind):
		return "Données invalides : type d'entrée inconnu."
	case errors.Is(err, domainjournal.ErrInvalidKBLink):
		return "Données invalides : KB liée invalide."
	default:
		return "Données invalides : contenu de la note vide."
	}
}

// journalValidationMessage identifie le champ fautif (date ou contenu) et
// demande son signalement thématique — aucune couleur inline.
func journalValidationMessage(err error) gomponents.Node {
	field := "content"
	if errors.Is(err, domainjournal.ErrInvalidDate) {
		field = "date"
	} else if !errors.Is(err, domainjournal.ErrEmptyContent) {
		field = ""
	}
	nodes := []gomponents.Node{errorMessage(journalValidationText(err))}
	if field != "" {
		nodes = append(nodes, gomponents.El("script", gomponents.Raw(focusFieldScript(field))))
	}
	return gomponents.Group(nodes)
}

// journalInputFromRequest décode le formulaire : legacy (date + contenu
// libre) ou structuré (structured=1 + item_<i>_{time,kind,kb,content}).
func journalInputFromRequest(r *http.Request) dto.JournalInput {
	date := r.FormValue("date")
	if r.FormValue("structured") != "1" {
		return dto.JournalInput{
			Date:    date,
			Content: r.FormValue("content"),
		}
	}
	count := journalItemCount(r)
	items := make([]dto.JournalItemInput, 0, count)
	for i := 0; i < count; i++ {
		prefix := "item_" + strconv.Itoa(i) + "_"
		items = append(items, dto.JournalItemInput{
			Date:    date,
			Time:    r.FormValue(prefix + "time"),
			Kind:    domainjournal.Kind(r.FormValue(prefix + "kind")),
			KBLink:  r.FormValue(prefix + "kb"),
			Content: r.FormValue(prefix + "content"),
		})
	}
	return dto.JournalInput{Date: date, Items: items}
}
