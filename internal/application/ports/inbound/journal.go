package inbound

import (
	"context"

	"grz/internal/application/dto"
	domainjournal "grz/internal/domain/journal"
)

// JournalApplication exposes the daily-journal use cases to inbound
// adapters. The date of the day ("today") and item hour are supplied by the
// inbound adapter so use cases stay deterministic.
type JournalApplication interface {
	Page(ctx context.Context, today string) (dto.JournalPage, error)
	Entry(ctx context.Context, date string) (dto.JournalEntryPage, error)
	Create(ctx context.Context, input dto.JournalInput) (domainjournal.Day, error)
	AddItem(ctx context.Context, input dto.JournalItemInput) (domainjournal.Day, error)
	Update(ctx context.Context, input dto.JournalInput) (domainjournal.Day, error)
	Delete(ctx context.Context, date string) error
	Search(ctx context.Context, criteria dto.JournalSearchCriteria) (dto.JournalSearchPage, error)
}
