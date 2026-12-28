package outbound

import (
	"context"

	domainjournal "grz/internal/domain/journal"
)

// JournalRepository is the persistence port required by the journal
// application. Entries live in the same storage directory as KBs but are
// identified by date; the adapter owns the file naming convention.
type JournalRepository interface {
	Save(ctx context.Context, day domainjournal.Day) error
	Exists(ctx context.Context, date string) (bool, error)
	ByDate(ctx context.Context, date string) (*domainjournal.Day, error)
	Entries(ctx context.Context) ([]domainjournal.Day, error)
	Delete(ctx context.Context, date string) error
}
