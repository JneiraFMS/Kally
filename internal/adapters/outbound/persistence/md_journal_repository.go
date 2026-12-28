package persistence

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"grz/internal/application/ports/outbound"
	domainjournal "grz/internal/domain/journal"
	"grz/internal/journalfile"
)

// journalFilePrefix est la convention de nommage des fichiers du journal
// dans le répertoire partagé avec les KB : un fichier par jour,
// journal-<date>.md.
const journalFilePrefix = "journal-"

// MDJournalRepository stores one journal day per Markdown file, named
// journal-<date>.md. Legacy days are raw markdown; enriched days use the
// journalfile codec (additive HTML-comment header and markers).
type MDJournalRepository struct {
	dir string
}

// NewMDJournalRepository creates a journal repository rooted at dir (the
// directory shared with the KB repository).
func NewMDJournalRepository(dir string) *MDJournalRepository {
	return &MDJournalRepository{dir: dir}
}

func (r *MDJournalRepository) path(date string) string {
	return filepath.Join(r.dir, journalFilePrefix+date+".md")
}

// Save creates or replaces the file of the day.
func (r *MDJournalRepository) Save(ctx context.Context, day domainjournal.Day) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("journal md: %w", err)
	}
	// date validée par le domaine à l'entrée ; contrôle défensif ici :
	// la date devient un nom de fichier, refuse celle qui ne l'est pas.
	if err := domainjournal.ValidateDate(day.Date); err != nil {
		return err
	}
	if err := os.MkdirAll(r.dir, 0o755); err != nil {
		return fmt.Errorf("journal md: création du répertoire: %w", err)
	}
	if err := os.WriteFile(r.path(day.Date), []byte(journalfile.Serialize(day)), 0o644); err != nil {
		return fmt.Errorf("journal md: écriture de %s: %w", day.Date, err)
	}
	return nil
}

// Exists reports whether the day's file exists.
func (r *MDJournalRepository) Exists(ctx context.Context, date string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, fmt.Errorf("journal md: %w", err)
	}
	if err := domainjournal.ValidateDate(date); err != nil {
		return false, err
	}
	_, err := os.Stat(r.path(date))
	if errors.Is(err, fs.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("journal md: stat %s: %w", date, err)
	}
	return true, nil
}

// ByDate reads one day by date, ErrNotFound when absent.
func (r *MDJournalRepository) ByDate(ctx context.Context, date string) (*domainjournal.Day, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("journal md: %w", err)
	}
	if err := domainjournal.ValidateDate(date); err != nil {
		return nil, err
	}
	data, err := os.ReadFile(r.path(date))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("%w: %s", domainjournal.ErrNotFound, date)
	}
	if err != nil {
		return nil, fmt.Errorf("journal md: lecture %s: %w", date, err)
	}
	day, err := journalfile.Parse(date, string(data))
	if err != nil {
		if errors.Is(err, domainjournal.ErrEmptyContent) {
			return nil, fmt.Errorf("%w: %s", domainjournal.ErrEmptyContent, date)
		}
		return nil, err
	}
	return &day, nil
}

// Entries reads all journal days, ignoring files that are not entries
// (KB files, a corrupted journal name recorded by hand, or empty files).
func (r *MDJournalRepository) Entries(ctx context.Context) ([]domainjournal.Day, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("journal md: %w", err)
	}
	dirEntries, err := os.ReadDir(r.dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []domainjournal.Day{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("journal md: lecture du répertoire: %w", err)
	}

	days := make([]domainjournal.Day, 0, len(dirEntries))
	for _, d := range dirEntries {
		if d.IsDir() || !strings.HasPrefix(d.Name(), journalFilePrefix) || !strings.HasSuffix(d.Name(), ".md") {
			continue
		}
		date := strings.TrimSuffix(strings.TrimPrefix(d.Name(), journalFilePrefix), ".md")
		day, err := r.ByDate(ctx, date)
		if err != nil {
			// nom de fichier invalide ou fichier vide (édité à la main) :
			// ignoré, comme un fichier étranger (le journal reste sûr par
			// défaut).
			if errors.Is(err, domainjournal.ErrInvalidDate) || errors.Is(err, domainjournal.ErrEmptyContent) {
				continue
			}
			return nil, err
		}
		days = append(days, *day)
	}
	return domainjournal.DaysDesc(days), nil
}

// Delete removes the day's file, or returns ErrNotFound when absent.
func (r *MDJournalRepository) Delete(ctx context.Context, date string) error {
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("journal md: %w", err)
	}
	if err := domainjournal.ValidateDate(date); err != nil {
		return err
	}
	if err := os.Remove(r.path(date)); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("journal md: %w: %s", domainjournal.ErrNotFound, date)
	} else if err != nil {
		return fmt.Errorf("journal md: suppression %s: %w", date, err)
	}
	return nil
}

var _ outbound.JournalRepository = (*MDJournalRepository)(nil)
