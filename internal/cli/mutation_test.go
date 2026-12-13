package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mutationDataOf(t *testing.T, stdout string) mutationData {
	t.Helper()
	return decodeData[mutationData](t, stdout)
}

func TestMkdirAndTouchDryRun(t *testing.T) {
	dir := t.TempDir()
	planned := filepath.Join(dir, "nested", "one")
	code, stdout, stderr := runCLI(t, "-c", "mkdir", planned, "--parents", "--dry-run", "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); !data.DryRun || data.Operations[0].Status != "planned" {
		t.Fatalf("data = %#v", data)
	}
	if _, err := os.Stat(planned); !os.IsNotExist(err) {
		t.Fatal("dry run created the directory")
	}

	code, _, stderr = runCLI(t, "-c", "mkdir", planned, "--parents")
	if code != ExitOK {
		t.Fatalf("mkdir exit = %d (stderr %q)", code, stderr)
	}
	if info, err := os.Stat(planned); err != nil || !info.IsDir() {
		t.Fatalf("directory missing: %v", err)
	}

	file := filepath.Join(dir, "file.txt")
	code, stdout, stderr = runCLI(t, "-c", "touch", file, "--dry-run", "--json")
	if code != ExitOK {
		t.Fatalf("touch dry exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); data.Operations[0].Status != "planned" {
		t.Fatalf("data = %#v", data)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("dry run created the file")
	}

	code, _, stderr = runCLI(t, "-c", "touch", file)
	if code != ExitOK {
		t.Fatalf("touch exit = %d (stderr %q)", code, stderr)
	}
	if info, err := os.Stat(file); err != nil || info.Size() != 0 {
		t.Fatalf("file = %v, %v", info, err)
	}
}

func TestRenameAndTransferOverwrites(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	mustWrite(t, source, []byte("source"))
	existing := filepath.Join(dir, "existing.txt")
	mustWrite(t, existing, []byte("existing"))

	code, _, stderr := runCLI(t, "-c", "rename", source, "existing.txt")
	if code != ExitRuntime || !strings.Contains(stderr, "already exists") {
		t.Fatalf("rename exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("source changed after refused rename: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "rename", source, "renamed.txt", "--force")
	if code != ExitOK {
		t.Fatalf("force rename exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "renamed.txt")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "copy", filepath.Join(dir, "renamed.txt"), existing)
	if code != ExitRuntime || !strings.Contains(stderr, "already exists") {
		t.Fatalf("copy exit = %d (stderr %q)", code, stderr)
	}
	data, err := os.ReadFile(existing)
	if err != nil || string(data) != "existing" {
		t.Fatalf("copy changed the destination: %q %v", data, err)
	}

	code, _, stderr = runCLI(t, "-c", "copy", filepath.Join(dir, "renamed.txt"), existing, "--force")
	if code != ExitOK {
		t.Fatalf("force copy exit = %d (stderr %q)", code, stderr)
	}
	data, err = os.ReadFile(existing)
	if err != nil || string(data) != "source" {
		t.Fatalf("copy content = %q %v", data, err)
	}

	code, _, stderr = runCLI(t, "-c", "copy", filepath.Join(dir, "missing.txt"), existing, "--force")
	if code != ExitRuntime {
		t.Fatalf("missing source exit = %d (stderr %q)", code, stderr)
	}
	data, err = os.ReadFile(existing)
	if err != nil || string(data) != "source" {
		t.Fatalf("failed force copy changed the destination: %q %v", data, err)
	}
}

func TestDeleteGatesAndRootRefusal(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "remove.txt")
	mustWrite(t, file, []byte("x"))

	root := filepath.VolumeName(dir) + string(filepath.Separator)
	code, _, stderr := runCLI(t, "-c", "delete", root, "--dry-run")
	if code != ExitRuntime || !strings.Contains(stderr, "filesystem root") {
		t.Fatalf("root exit = %d (stderr %q)", code, stderr)
	}

	code, _, stderr = runCLI(t, "-c", "delete", file)
	if code != ExitUsage || !strings.Contains(stderr, "--yes") {
		t.Fatalf("trash gate exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("gated delete removed the file: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "delete", file, "--permanent")
	if code != ExitUsage || !strings.Contains(stderr, "--permanent and --yes") {
		t.Fatalf("permanent gate exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("gated permanent delete removed the file: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "delete", file)
	if code != ExitUsage {
		t.Fatalf("trash without yes exit = %d (stderr %q)", code, stderr)
	}
	code, stdout, stderr := runCLI(t, "-c", "delete", file, "--dry-run", "--json")
	if code != ExitOK {
		t.Fatalf("dry exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); data.Operations[0].Mode != "trash" || data.Operations[0].Status != "planned" {
		t.Fatalf("dry data = %#v", data)
	}
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("dry delete removed the file: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "delete", file, "--permanent", "--yes")
	if code != ExitOK {
		t.Fatalf("permanent exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatalf("file still exists: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "delete")
	if code != ExitUsage || !strings.Contains(stderr, "at least one path") {
		t.Fatalf("empty exit = %d (stderr %q)", code, stderr)
	}
}

func TestMutationPathIngestion(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "first.txt")
	second := filepath.Join(dir, "second.txt")
	payload, err := json.Marshal(map[string]any{
		"schema": "digo.cli/v1",
		"data":   map[string]any{"paths": []string{first, second}},
	})
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := ExecuteWithInput(t, string(payload), "-c", "touch", "--from", "-", "--json")
	if code != ExitOK {
		t.Fatalf("touch exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); len(data.Operations) != 2 || data.Succeeded != 2 {
		t.Fatalf("data = %#v", data)
	}

	code, stdout, stderr = ExecuteWithInput(t, first+"\x00"+second+"\x00", "-c", "delete", "--null", "--dry-run", "--json")
	if code != ExitOK {
		t.Fatalf("null exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); len(data.Operations) != 2 {
		t.Fatalf("null data = %#v", data)
	}

	destination := filepath.Join(dir, "destination")
	if err := os.Mkdir(destination, 0o755); err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr = ExecuteWithInput(t, first+"\n"+second+"\n", "-c", "copy", "--from", "-", destination, "--json")
	if code != ExitOK {
		t.Fatalf("copy exit = %d (stderr %q)", code, stderr)
	}
	if data := mutationDataOf(t, stdout); data.Succeeded != 2 {
		t.Fatalf("copy data = %#v", data)
	}
	for _, name := range []string{"first.txt", "second.txt"} {
		if _, err := os.Stat(filepath.Join(destination, name)); err != nil {
			t.Fatalf("%s missing: %v", name, err)
		}
	}

	code, _, stderr = runCLI(t, "-c", "touch", first, "--from", first)
	if code != ExitUsage || !strings.Contains(stderr, "not both") {
		t.Fatalf("mixed exit = %d (stderr %q)", code, stderr)
	}
}

func TestDupesApplyDryRunAndPermanent(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	mustWrite(t, first, []byte("same content"))
	mustWrite(t, second, []byte("same content"))

	code, _, stderr := runCLI(t, "-c", "dupes", dir, "--apply")
	if code != ExitUsage || !strings.Contains(stderr, "--keep") {
		t.Fatalf("apply without keep exit = %d (stderr %q)", code, stderr)
	}

	code, stdout, stderr := runCLI(t, "-c", "dupes", dir, "--min-size", "1", "--keep", "first", "--apply", "--dry-run", "--json")
	if code != ExitOK {
		t.Fatalf("dry exit = %d (stderr %q)", code, stderr)
	}
	if data := decodeData[dupesData](t, stdout); data.Applied || len(data.Selected) != 1 {
		t.Fatalf("dry data = %#v", data)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatal("dry run removed a copy")
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatal("dry run removed a copy")
	}

	code, _, stderr = runCLI(t, "-c", "dupes", dir, "--min-size", "1", "--keep", "first", "--apply")
	if code != ExitUsage || !strings.Contains(stderr, "--yes") {
		t.Fatalf("apply gate exit = %d (stderr %q)", code, stderr)
	}

	code, stdout, stderr = runCLI(t, "-c", "dupes", dir, "--min-size", "1", "--keep", "first", "--apply", "--permanent", "--yes", "--json")
	if code != ExitOK {
		t.Fatalf("apply exit = %d (stderr %q)", code, stderr)
	}
	data := decodeData[dupesData](t, stdout)
	if !data.Applied || data.Removed != 1 || data.DeleteMode != "permanent" {
		t.Fatalf("apply data = %#v", data)
	}
	remaining := 0
	for _, path := range []string{first, second} {
		if _, err := os.Stat(path); err == nil {
			remaining++
		}
	}
	if remaining != 1 {
		t.Fatalf("remaining copies = %d", remaining)
	}
}
