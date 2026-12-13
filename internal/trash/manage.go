package trash

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"time"
)

// Entry describes one item in the operating system trash.
type Entry struct {
	// Name is the unique name the item has inside the trash.
	Name string `json:"name"`
	// Path is the current absolute path of the trashed item.
	Path string `json:"path"`
	// OriginalPath is the path the item had before it was trashed. It is empty
	// when the platform keeps no metadata and the item was not trashed by Digo.
	OriginalPath string `json:"original_path,omitempty"`
	// DeletedAt is the deletion time, or the zero time when unknown.
	DeletedAt time.Time `json:"deleted_at,omitempty"`
	// Size is the item size in bytes, or zero when unknown.
	Size int64 `json:"size,omitempty"`
	// Directory reports whether the item is a directory.
	Directory bool `json:"directory"`
	// InfoPath is the metadata file that belongs to the item, when present.
	InfoPath string `json:"-"`
}

// List returns every item the current user can see in the operating system
// trash, newest first. Entries that cannot be read are reported as failures.
func List() ([]Entry, error) {
	entries, errs := trashEntries()
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].DeletedAt.Equal(entries[j].DeletedAt) {
			return entries[i].Name < entries[j].Name
		}
		return entries[i].DeletedAt.After(entries[j].DeletedAt)
	})
	if len(errs) > 0 {
		return entries, errors.Join(errs...)
	}
	return entries, nil
}

// Restored reports one item that returned to a path.
type Restored struct {
	Entry  Entry
	Target string
}

// RestoreResult reports the outcome of a restore batch.
type RestoreResult struct {
	Restored []Restored
	Failed   []Failure
}

// AllSucceeded reports whether every selected item was restored.
func (r RestoreResult) AllSucceeded() bool { return len(r.Failed) == 0 }

// Restore returns entries to their original paths. When to is not empty, items
// go to that directory instead. An existing target is refused unless overwrite
// is set. Paths are validated before anything moves.
func Restore(ctx context.Context, entries []Entry, overwrite bool, to string) (RestoreResult, error) {
	result := RestoreResult{Restored: make([]Restored, 0, len(entries))}
	if ctx == nil {
		ctx = context.Background()
	}
	if to != "" {
		absolute, err := filepath.Abs(to)
		if err != nil {
			return result, err
		}
		to = filepath.Clean(absolute)
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return result, err
		}
		target, err := restoreTarget(entry, to, overwrite)
		if err != nil {
			result.Failed = append(result.Failed, Failure{Path: entry.Name, Err: err})
			continue
		}
		if _, err := os.Lstat(entry.Path); err != nil {
			result.Failed = append(result.Failed, Failure{Path: entry.Name, Err: err})
			continue
		}
		if err := moveAcross(entry.Path, target); err != nil {
			result.Failed = append(result.Failed, Failure{Path: entry.Name, Err: err})
			continue
		}
		if entry.InfoPath != "" {
			_ = os.Remove(entry.InfoPath)
		}
		result.Restored = append(result.Restored, Restored{Entry: entry, Target: target})
	}
	return result, nil
}

func restoreTarget(entry Entry, to string, overwrite bool) (string, error) {
	var target string
	switch {
	case to != "":
		name := filepath.Base(entry.OriginalPath)
		if entry.OriginalPath == "" {
			name = entry.Name
		}
		target = filepath.Join(to, name)
	case entry.OriginalPath != "":
		if !filepath.IsAbs(entry.OriginalPath) {
			return "", fmt.Errorf("%w: original path %q is not absolute", ErrInvalidPath, entry.OriginalPath)
		}
		target = filepath.Clean(entry.OriginalPath)
	default:
		return "", fmt.Errorf("%w: the original path of %q is unknown; pass --to", ErrInvalidPath, entry.Name)
	}
	if err := validateTarget(target); err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return "", fmt.Errorf("create parent directory: %w", err)
	}
	if _, err := os.Lstat(target); err == nil {
		if !overwrite {
			return "", fmt.Errorf("target %s already exists; pass --force to replace it", target)
		}
		if err := os.RemoveAll(target); err != nil {
			return "", fmt.Errorf("replace target: %w", err)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return "", err
	}
	return target, nil
}

// Empty removes every item in the operating system trash.
func Empty(ctx context.Context) (int, error) {
	entries, listErr := List()
	removed, err := emptyEntries(ctx, entries)
	if listErr != nil {
		if err != nil {
			return removed, errors.Join(listErr, err)
		}
		return removed, listErr
	}
	return removed, err
}

func emptyEntries(ctx context.Context, entries []Entry) (int, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	removed := 0
	failures := make([]error, 0)
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return removed, err
		}
		if err := os.RemoveAll(entry.Path); err != nil {
			failures = append(failures, Failure{Path: entry.Name, Err: err})
			continue
		}
		if entry.InfoPath != "" {
			_ = os.Remove(entry.InfoPath)
		}
		removed++
	}
	if len(failures) > 0 {
		return removed, errors.Join(failures...)
	}
	return removed, nil
}

func statEntry(path string) (int64, bool) {
	info, err := os.Lstat(path)
	if err != nil {
		return 0, false
	}
	return info.Size(), info.IsDir()
}
