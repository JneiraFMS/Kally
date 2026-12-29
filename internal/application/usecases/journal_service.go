package usecases

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"grz/internal/application"
	"grz/internal/application/dto"
	"grz/internal/application/ports/inbound"
	"grz/internal/application/ports/outbound"
	domainjournal "grz/internal/domain/journal"
	domainkb "grz/internal/domain/kb"
)

// JournalService orchestrates daily-journal use cases through the
// journal-repository port. The KB repository supplies existing KB IDs for
// the composer selector and wiki-link resolution. Deterministic: today and
// item hours are injected by the inbound adapter.
type JournalService struct {
	repo   outbound.JournalRepository
	kbRepo outbound.KBRepository
}

// NewJournalService injects the repositories required by the journal use
// cases.
func NewJournalService(repo outbound.JournalRepository, kbRepo outbound.KBRepository) *JournalService {
	return &JournalService{repo: repo, kbRepo: kbRepo}
}

func (s *JournalService) knownIDs(ctx context.Context) ([]string, error) {
	if s.kbRepo == nil {
		return []string{}, nil
	}
	items, err := s.kbRepo.FindAll(ctx)
	if err != nil {
		return nil, err
	}
	return domainkb.IDs(items), nil
}

// Page assembles the daily-journal page: days newest first, whether today's
// note exists, and existing KB IDs for the composer and wiki links. today
// (ex. "2026-11-03") comes from the inbound adapter.
func (s *JournalService) Page(ctx context.Context, today string) (dto.JournalPage, error) {
	entries, err := s.repo.Entries(ctx)
	if err != nil {
		return dto.JournalPage{}, err
	}
	exists, err := s.repo.Exists(ctx, today)
	if err != nil {
		return dto.JournalPage{}, err
	}
	known, err := s.knownIDs(ctx)
	if err != nil {
		return dto.JournalPage{}, err
	}
	return dto.JournalPage{
		Today:       today,
		TodayExists: exists,
		Entries:     domainjournal.DaysDesc(entries),
		KnownIDs:    known,
	}, nil
}

// Entry assembles one day page with day navigation (previous = older,
// next = newer) and known KB IDs, refusing absent days through the domain
// error.
func (s *JournalService) Entry(ctx context.Context, date string) (dto.JournalEntryPage, error) {
	entries, err := s.repo.Entries(ctx)
	if err != nil {
		return dto.JournalEntryPage{}, err
	}
	for _, entry := range entries {
		if entry.Date != date {
			continue
		}
		prev, next := domainjournal.NeighborDates(entries, date)
		known, err := s.knownIDs(ctx)
		if err != nil {
			return dto.JournalEntryPage{}, err
		}
		return dto.JournalEntryPage{Entry: entry, Prev: prev, Next: next, KnownIDs: known}, nil
	}
	return dto.JournalEntryPage{}, fmt.Errorf("%w: %s", domainjournal.ErrNotFound, date)
}

// Create validates and persists a new journal day as a single legacy note,
// refusing to overwrite a day that already has an entry.
func (s *JournalService) Create(ctx context.Context, input dto.JournalInput) (domainjournal.Day, error) {
	day, err := domainjournal.NewDay(input.Date, []domainjournal.Item{{
		Kind:    domainjournal.KindNote,
		Content: input.Content,
	}})
	if err != nil {
		return domainjournal.Day{}, err
	}
	exists, err := s.repo.Exists(ctx, day.Date)
	if err != nil {
		return domainjournal.Day{}, err
	}
	if exists {
		return domainjournal.Day{}, fmt.Errorf("%w: %s", application.ErrAlreadyExists, day.Date)
	}
	if err := s.repo.Save(ctx, day); err != nil {
		return domainjournal.Day{}, err
	}
	return day, nil
}

// AddItem adds a timestamped entry to the day, creating the day when it does
// not exist yet. Existing entries and their metadata are preserved.
func (s *JournalService) AddItem(ctx context.Context, input dto.JournalItemInput) (domainjournal.Day, error) {
	if err := domainjournal.ValidateDate(input.Date); err != nil {
		return domainjournal.Day{}, err
	}
	item, err := domainjournal.NewItem(input.Time, input.Kind, input.KBLink, input.Content)
	if err != nil {
		return domainjournal.Day{}, err
	}

	existing, err := s.repo.ByDate(ctx, input.Date)
	switch {
	case err == nil:
		items := append(append([]domainjournal.Item(nil), existing.Items...), item)
		day, err := domainjournal.NewDay(input.Date, items)
		if err != nil {
			return domainjournal.Day{}, err
		}
		if err := s.repo.Save(ctx, day); err != nil {
			return domainjournal.Day{}, err
		}
		return day, nil
	case errors.Is(err, domainjournal.ErrNotFound):
		day, err := domainjournal.NewDay(input.Date, []domainjournal.Item{item})
		if err != nil {
			return domainjournal.Day{}, err
		}
		if err := s.repo.Save(ctx, day); err != nil {
			return domainjournal.Day{}, err
		}
		return day, nil
	default:
		return domainjournal.Day{}, err
	}
}

// Update validates and persists the entries of a day. A legacy input
// (Items == nil) replaces the day with a single note; a structured input
// (Items != nil) replaces all entries with their metadata (used by the
// multi-entry edit form, which pre-fills every field).
func (s *JournalService) Update(ctx context.Context, input dto.JournalInput) (domainjournal.Day, error) {
	var items []domainjournal.Item
	if input.Items == nil {
		items = []domainjournal.Item{{Kind: domainjournal.KindNote, Content: input.Content}}
	} else {
		items = make([]domainjournal.Item, 0, len(input.Items))
		for _, itemInput := range input.Items {
			item, err := domainjournal.NewItem(itemInput.Time, itemInput.Kind, itemInput.KBLink, itemInput.Content)
			if err != nil {
				return domainjournal.Day{}, err
			}
			items = append(items, item)
		}
	}
	day, err := domainjournal.NewDay(input.Date, items)
	if err != nil {
		return domainjournal.Day{}, err
	}
	if err := s.repo.Save(ctx, day); err != nil {
		return domainjournal.Day{}, err
	}
	return day, nil
}

// Delete removes a journal day by date, propagating ErrNotFound.
func (s *JournalService) Delete(ctx context.Context, date string) error {
	return s.repo.Delete(ctx, date)
}

// Search filters every journal item by full-text query and optional kind/KB
// criteria, newest days first, and exposes known KB IDs for the filter
// selector. An unknown kind filter is rejected with ErrInvalidKind.
func (s *JournalService) Search(ctx context.Context, criteria dto.JournalSearchCriteria) (dto.JournalSearchPage, error) {
	criteria.Query = strings.TrimSpace(criteria.Query)
	criteria.KB = strings.TrimSpace(criteria.KB)
	if criteria.Kind != "" {
		normalized, err := domainjournal.NormalizeKind(criteria.Kind)
		if err != nil {
			return dto.JournalSearchPage{}, err
		}
		criteria.Kind = normalized
	}
	entries, err := s.repo.Entries(ctx)
	if err != nil {
		return dto.JournalSearchPage{}, err
	}
	known, err := s.knownIDs(ctx)
	if err != nil {
		return dto.JournalSearchPage{}, err
	}
	return dto.JournalSearchPage{
		Criteria: criteria,
		Hits: domainjournal.Search(entries, domainjournal.SearchCriteria{
			Query: criteria.Query,
			Kind:  criteria.Kind,
			KB:    criteria.KB,
		}),
		KnownIDs: known,
	}, nil
}

var _ inbound.JournalApplication = (*JournalService)(nil)
