package analyzer

import (
	"fmt"
	"time"

	"github.com/MPCodeWriter21/digo-tui/internal/filters"
)

// PathError is a non-fatal error for one path. Scanning continues after it is
// collected.
type PathError struct {
	Op   string
	Path string
	Err  error
}

// Error implements error.
func (e PathError) Error() string {
	return fmt.Sprintf("%s %s: %v", e.Op, e.Path, e.Err)
}

// Unwrap returns the underlying error.
func (e PathError) Unwrap() error { return e.Err }

// Progress is a throttled snapshot of an active scan.
type Progress struct {
	Entries     int64
	Files       int64
	Directories int64
	Symlinks    int64
	Other       int64
	Bytes       int64
	Errors      int
	CurrentPath string
}

// ProgressFunc receives throttled progress updates.
type ProgressFunc func(Progress)

// Result summarises a finished or cancelled scan. Entries counts emitted
// entries after filters.
type Result struct {
	Entries     int64
	Files       int64
	Directories int64
	Symlinks    int64
	Other       int64
	Bytes       int64
	Errors      []PathError
}

// Options configure a walk. Root is required. Workers and MaxDepth follow the
// config conventions: zero means one worker per CPU and unlimited depth.
type Options struct {
	Root     string
	Workers  int
	MaxDepth int
	// MinFileSize skips regular files smaller than this many bytes before they
	// are emitted. Zero emits every file.
	MinFileSize int64
	// MaxFileSize skips regular files larger than this many bytes. Zero keeps
	// every size.
	MaxFileSize int64
	// ModifiedAfter keeps only regular files modified after this time. The
	// zero time keeps every file.
	ModifiedAfter time.Time
	// ModifiedBefore keeps only regular files modified before this time. The
	// zero time keeps every file.
	ModifiedBefore time.Time
	FollowSymlinks bool
	// TrackFileIdentity retains file identity so Entry.SameFile can detect
	// hard-link aliases. It costs memory per emitted entry.
	TrackFileIdentity bool
	Filters           filters.Set
	Progress          ProgressFunc
	Visit             func(Entry) error
}

// allowsFile reports whether a regular file passes the size and time bounds.
func (o Options) allowsFile(entry Entry) bool {
	if entry.Size < o.MinFileSize {
		return false
	}
	if o.MaxFileSize > 0 && entry.Size > o.MaxFileSize {
		return false
	}
	if !o.ModifiedAfter.IsZero() && !entry.ModTime.After(o.ModifiedAfter) {
		return false
	}
	if !o.ModifiedBefore.IsZero() && !entry.ModTime.Before(o.ModifiedBefore) {
		return false
	}
	return true
}
