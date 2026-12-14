package batch

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/MPCodeWriter21/digo-tui/internal/platform"
)

// DefaultJournalKeep is the number of undo journals kept on disk.
const DefaultJournalKeep = 50

// ErrJournalNotFound reports an unknown undo id.
var ErrJournalNotFound = errors.New("undo journal not found")

// JournalEntry is one old and new path pair.
type JournalEntry struct {
	Old string `json:"old"`
	New string `json:"new"`
}

// Journal records one applied batch so another process can undo it.
type Journal struct {
	ID        string         `json:"id"`
	Command   string         `json:"command"`
	CreatedAt string         `json:"created_at"`
	Root      string         `json:"root"`
	Entries   []JournalEntry `json:"entries"`
	// Undone marks a journal that batch undo reversed. batch redo applies it
	// again and clears the mark.
	Undone bool `json:"undone"`
}

// EntryCount returns the number of recorded changes.
func (j Journal) EntryCount() int { return len(j.Entries) }

// Store reads and writes undo journals under one directory.
type Store struct {
	Dir string
}

// DefaultStore returns the store under platform.UserStateDir("digo")/undo.
func DefaultStore() (Store, error) {
	base, err := platform.UserStateDir("digo")
	if err != nil {
		return Store{}, err
	}
	return Store{Dir: filepath.Join(base, "undo")}, nil
}

// NewJournalID returns a time-ordered id with a random suffix.
func NewJournalID(now time.Time) string {
	var suffix [4]byte
	_, _ = rand.Read(suffix[:])
	return now.UTC().Format("20060102-150405") + "-" + hex.EncodeToString(suffix[:])
}

// Write stores the journal as mode 0600 and prunes older journals.
func (s Store) Write(journal Journal) error {
	if journal.ID == "" {
		return errors.New("journal needs an id")
	}
	if strings.ContainsAny(journal.ID, `/\`) || journal.ID == "." || journal.ID == ".." {
		return fmt.Errorf("journal id %q is not a safe file name", journal.ID)
	}
	if err := os.MkdirAll(s.Dir, 0o700); err != nil {
		return err
	}
	data, err := marshalJournal(journal)
	if err != nil {
		return err
	}
	path := s.path(journal.ID)
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	if err := os.Chmod(path, 0o600); err != nil {
		return err
	}
	_, err = s.Prune(DefaultJournalKeep)
	return err
}

// List returns the journals newest first. Malformed files are skipped.
func (s Store) List() ([]Journal, error) {
	entries, err := os.ReadDir(s.Dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, nil
		}
		return nil, err
	}
	journals := make([]Journal, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		journal, err := s.Load(strings.TrimSuffix(entry.Name(), ".json"))
		if err != nil {
			continue
		}
		journals = append(journals, journal)
	}
	sort.Slice(journals, func(i, j int) bool { return journals[i].ID > journals[j].ID })
	return journals, nil
}

// Load reads one journal by id.
func (s Store) Load(id string) (Journal, error) {
	if id == "" || strings.ContainsAny(id, `/\`) {
		return Journal{}, ErrJournalNotFound
	}
	data, err := os.ReadFile(s.path(id))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return Journal{}, ErrJournalNotFound
		}
		return Journal{}, err
	}
	var journal Journal
	if err := json.Unmarshal(data, &journal); err != nil {
		return Journal{}, err
	}
	if journal.ID == "" {
		journal.ID = id
	}
	return parseJournal(journal)
}

// ClearUndone removes the journals that can still be redone. A new applied
// batch calls it so redo never crosses a newer change.
func (s Store) ClearUndone() error {
	journals, err := s.List()
	if err != nil {
		return err
	}
	for _, journal := range journals {
		if !journal.Undone {
			continue
		}
		if err := s.Remove(journal.ID); err != nil {
			return err
		}
	}
	return nil
}

// Remove deletes one journal.
func (s Store) Remove(id string) error {
	err := os.Remove(s.path(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Prune keeps the newest keep journals and returns the removed ids.
func (s Store) Prune(keep int) ([]string, error) {
	if keep < 0 {
		return nil, errors.New("keep must be zero or greater")
	}
	journals, err := s.List()
	if err != nil {
		return nil, err
	}
	removed := make([]string, 0)
	for index, journal := range journals {
		if index < keep {
			continue
		}
		if err := s.Remove(journal.ID); err != nil {
			return removed, err
		}
		removed = append(removed, journal.ID)
	}
	return removed, nil
}

func (s Store) path(id string) string {
	return filepath.Join(s.Dir, id+".json")
}

func marshalJournal(journal Journal) ([]byte, error) {
	data, err := json.MarshalIndent(journal, "", "  ")
	if err != nil {
		return nil, err
	}
	return append(data, '\n'), nil
}

// parseJournal validates required fields after decoding.
func parseJournal(journal Journal) (Journal, error) {
	if journal.ID == "" {
		return Journal{}, errors.New("journal is missing an id")
	}
	if journal.Command == "" {
		return Journal{}, errors.New("journal is missing a command")
	}
	return journal, nil
}

// JournalPath exposes the file path for tests and diagnostics.
func (s Store) JournalPath(id string) string {
	return s.path(id)
}
