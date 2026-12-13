package trash

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRestoreReturnsToOriginalPath(t *testing.T) {
	dir := t.TempDir()
	trashed := filepath.Join(dir, "trash", "notes.txt")
	original := filepath.Join(dir, "docs", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(trashed), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(original), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(trashed, []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	info := filepath.Join(dir, "trash", "notes.txt.trashinfo")
	if err := os.WriteFile(info, []byte("[Trash Info]\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Restore(context.Background(), []Entry{{
		Name:         "notes.txt",
		Path:         trashed,
		OriginalPath: original,
		InfoPath:     info,
	}}, false, "")
	if err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if !result.AllSucceeded() || len(result.Restored) != 1 {
		t.Fatalf("result = %#v", result)
	}
	if result.Restored[0].Target != original {
		t.Fatalf("target = %q, want %q", result.Restored[0].Target, original)
	}
	if data, err := os.ReadFile(original); err != nil || string(data) != "hello" {
		t.Fatalf("restored file = %q %v", data, err)
	}
	if _, err := os.Stat(trashed); !os.IsNotExist(err) {
		t.Fatal("trashed copy still exists")
	}
	if _, err := os.Stat(info); !os.IsNotExist(err) {
		t.Fatal("metadata was not removed")
	}
}

func TestRestoreRefusesExistingTargetUnlessForced(t *testing.T) {
	dir := t.TempDir()
	trashed := filepath.Join(dir, "notes.txt")
	original := filepath.Join(dir, "restored", "notes.txt")
	if err := os.MkdirAll(filepath.Dir(original), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(trashed, []byte("new"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(original, []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}

	result, err := Restore(context.Background(), []Entry{{
		Name: "notes.txt", Path: trashed, OriginalPath: original,
	}}, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) != 1 || !strings.Contains(result.Failed[0].Error(), "already exists") {
		t.Fatalf("result = %#v", result)
	}
	if data, _ := os.ReadFile(original); string(data) != "old" {
		t.Fatal("existing target changed")
	}

	result, err = Restore(context.Background(), []Entry{{
		Name: "notes.txt", Path: trashed, OriginalPath: original,
	}}, true, "")
	if err != nil {
		t.Fatal(err)
	}
	if !result.AllSucceeded() {
		t.Fatalf("forced result = %#v", result)
	}
	if data, _ := os.ReadFile(original); string(data) != "new" {
		t.Fatalf("forced target = %q", data)
	}
}

func TestRestoreToDirectoryAndUnknownPath(t *testing.T) {
	dir := t.TempDir()
	trashed := filepath.Join(dir, "unknown.bin")
	if err := os.WriteFile(trashed, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(dir, "out")

	result, err := Restore(context.Background(), []Entry{{
		Name: "unknown.bin", Path: trashed,
	}}, false, target)
	if err != nil {
		t.Fatal(err)
	}
	if !result.AllSucceeded() {
		t.Fatalf("result = %#v", result)
	}
	if _, err := os.Stat(filepath.Join(target, "unknown.bin")); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(trashed, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	result, err = Restore(context.Background(), []Entry{{
		Name: "unknown.bin", Path: trashed,
	}}, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) != 1 || !strings.Contains(result.Failed[0].Error(), "--to") {
		t.Fatalf("result = %#v", result)
	}
}

func TestRestoreRefusesFilesystemRoot(t *testing.T) {
	dir := t.TempDir()
	trashed := filepath.Join(dir, "root.bin")
	if err := os.WriteFile(trashed, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	root := filepath.VolumeName(trashed) + string(filepath.Separator)

	result, err := Restore(context.Background(), []Entry{{
		Name: "root.bin", Path: trashed, OriginalPath: root,
	}}, false, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Failed) != 1 || !strings.Contains(result.Failed[0].Error(), "filesystem root") {
		t.Fatalf("result = %#v", result)
	}
}

func TestEmptyRemovesKnownEntries(t *testing.T) {
	dir := t.TempDir()
	entryPath := filepath.Join(dir, "file.txt")
	infoPath := filepath.Join(dir, "file.txt.trashinfo")
	if err := os.WriteFile(entryPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(infoPath, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	removed, err := emptyEntries(context.Background(), []Entry{{
		Name: "file.txt", Path: entryPath, InfoPath: infoPath,
	}})
	if err != nil {
		t.Fatal(err)
	}
	if removed != 1 {
		t.Fatalf("removed = %d", removed)
	}
	if _, err := os.Stat(entryPath); !os.IsNotExist(err) {
		t.Fatal("entry still exists")
	}
	if _, err := os.Stat(infoPath); !os.IsNotExist(err) {
		t.Fatal("metadata still exists")
	}
}
