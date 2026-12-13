//go:build darwin

package trash

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDarwinSidecarRoundTrip(t *testing.T) {
	dir := t.TempDir()
	trashed := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(trashed, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	original := "/Users/example/Documents/notes.txt"
	if err := writeDarwinSidecar(trashed, original, "2026-12-13T10:30:00Z"); err != nil {
		t.Fatalf("writeDarwinSidecar: %v", err)
	}
	path, deletedAt := readDarwinSidecar(trashed)
	if path != original || deletedAt != "2026-12-13T10:30:00Z" {
		t.Fatalf("sidecar = %q %q", path, deletedAt)
	}
	if sidecar := darwinSidecarPath(trashed); sidecar == trashed {
		t.Fatal("sidecar path equals the trashed path")
	}
}
