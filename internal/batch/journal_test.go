package batch

import (
	"errors"
	"os"
	"runtime"
	"testing"
	"time"
)

func TestJournalStoreRoundTripAndPrune(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)

	ids := make([]string, 0, 3)
	for index := 0; index < 3; index++ {
		id := NewJournalID(now.Add(time.Duration(index) * time.Second))
		ids = append(ids, id)
		journal := Journal{
			ID:        id,
			Command:   "batch rename",
			CreatedAt: now.UTC().Format(time.RFC3339),
			Root:      "/data",
			Entries:   []JournalEntry{{Old: "/data/a", New: "/data/b"}},
		}
		if err := store.Write(journal); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}

	journals, err := store.List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}
	if len(journals) != 3 {
		t.Fatalf("journals = %d, want 3", len(journals))
	}
	if journals[0].ID != ids[2] {
		t.Fatalf("newest = %q, want %q", journals[0].ID, ids[2])
	}

	loaded, err := store.Load(ids[1])
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if loaded.EntryCount() != 1 || loaded.Entries[0].Old != "/data/a" || loaded.Root != "/data" {
		t.Fatalf("loaded = %#v", loaded)
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(store.JournalPath(ids[0]))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("journal mode = %o, want 600", info.Mode().Perm())
		}
	}

	removed, err := store.Prune(1)
	if err != nil {
		t.Fatalf("Prune: %v", err)
	}
	if len(removed) != 2 {
		t.Fatalf("removed = %v", removed)
	}
	journals, err = store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(journals) != 1 || journals[0].ID != ids[2] {
		t.Fatalf("journals after prune = %#v", journals)
	}
}

func TestJournalStoreMissingAndInvalid(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	if _, err := store.Load("nope"); !errors.Is(err, ErrJournalNotFound) {
		t.Fatalf("Load missing = %v", err)
	}
	if _, err := store.Load("../escape"); !errors.Is(err, ErrJournalNotFound) {
		t.Fatalf("Load traversal = %v", err)
	}
	if err := store.Remove("nope"); err != nil {
		t.Fatalf("Remove missing = %v", err)
	}
	journals, err := store.List()
	if err != nil || len(journals) != 0 {
		t.Fatalf("List empty = %v, %v", journals, err)
	}
}

func TestWriteKeepsNewestJournals(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	now := time.Date(2026, 12, 13, 10, 0, 0, 0, time.UTC)
	for index := 0; index < DefaultJournalKeep+3; index++ {
		journal := Journal{
			ID:        NewJournalID(now.Add(time.Duration(index) * time.Second)),
			Command:   "batch move",
			CreatedAt: now.UTC().Format(time.RFC3339),
			Root:      "/data",
			Entries:   []JournalEntry{{Old: "/data/a", New: "/data/b"}},
		}
		if err := store.Write(journal); err != nil {
			t.Fatalf("Write %d: %v", index, err)
		}
	}
	journals, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(journals) != DefaultJournalKeep {
		t.Fatalf("journals = %d, want %d", len(journals), DefaultJournalKeep)
	}
}

func TestUndoneJournalsRoundTripAndClear(t *testing.T) {
	store := Store{Dir: t.TempDir()}
	now := time.Date(2026, 12, 14, 10, 0, 0, 0, time.UTC)
	applied := Journal{
		ID: NewJournalID(now), Command: "batch rename",
		CreatedAt: now.UTC().Format(time.RFC3339), Root: "/data",
		Entries: []JournalEntry{{Old: "/data/a", New: "/data/b"}},
	}
	undone := Journal{
		ID: NewJournalID(now.Add(time.Second)), Command: "batch move",
		CreatedAt: now.UTC().Format(time.RFC3339), Root: "/data",
		Entries: []JournalEntry{{Old: "/data/c", New: "/data/d"}}, Undone: true,
	}
	for _, journal := range []Journal{applied, undone} {
		if err := store.Write(journal); err != nil {
			t.Fatalf("Write: %v", err)
		}
	}

	loaded, err := store.Load(undone.ID)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !loaded.Undone {
		t.Fatal("the undone mark did not survive the round trip")
	}

	if err := store.ClearUndone(); err != nil {
		t.Fatalf("ClearUndone: %v", err)
	}
	journals, err := store.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(journals) != 1 || journals[0].ID != applied.ID || journals[0].Undone {
		t.Fatalf("journals after clear = %#v", journals)
	}
}
