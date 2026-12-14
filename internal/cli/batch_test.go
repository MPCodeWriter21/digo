package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func useBatchState(t *testing.T) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_STATE_HOME", dir)
	t.Setenv("LOCALAPPDATA", dir)
	t.Setenv("HOME", dir)
}

func TestBatchRenamePlansThenAppliesAndUndoes(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	mustWrite(t, first, []byte("x"))
	mustWrite(t, second, []byte("x"))

	code, stdout, stderr := runCLI(t, "-c", "batch", "rename", first, second, "--prefix", "pre-", "--json")
	if code != ExitOK {
		t.Fatalf("plan exit = %d (stderr %q)", code, stderr)
	}
	plan := decodeData[batchPlanData](t, stdout)
	if !plan.DryRun || plan.Applied || plan.OK != 2 {
		t.Fatalf("plan = %#v", plan)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatal("plan changed a file")
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "rename", first, second, "--prefix", "pre-", "--apply", "--json")
	if code != ExitOK {
		t.Fatalf("apply exit = %d (stderr %q)", code, stderr)
	}
	applied := decodeData[batchPlanData](t, stdout)
	if !applied.Applied || applied.UndoID == "" {
		t.Fatalf("applied = %#v", applied)
	}
	if _, err := os.Stat(filepath.Join(dir, "pre-a.txt")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "list", "--json")
	if code != ExitOK {
		t.Fatalf("list exit = %d (stderr %q)", code, stderr)
	}
	if list := decodeData[batchListData](t, stdout); list.Total != 1 || list.Journals[0].Entries != 2 {
		t.Fatalf("list = %#v", list)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "undo", "--json")
	if code != ExitOK {
		t.Fatalf("undo exit = %d (stderr %q)", code, stderr)
	}
	if undo := decodeData[batchUndoData](t, stdout); undo.Undone != 2 || len(undo.Errors) != 0 {
		t.Fatalf("undo = %#v", undo)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("undo did not restore the original: %v", err)
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatalf("undo did not restore the original: %v", err)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "list", "--json")
	if code != ExitOK {
		t.Fatalf("list after undo exit = %d (stderr %q)", code, stderr)
	}
	if list := decodeData[batchListData](t, stdout); list.Total != 1 || !list.Journals[0].Undone {
		t.Fatalf("list after undo = %#v", list)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "redo", "--json")
	if code != ExitOK {
		t.Fatalf("redo exit = %d (stderr %q)", code, stderr)
	}
	if redo := decodeData[batchRedoData](t, stdout); redo.Redone != 2 || len(redo.Errors) != 0 {
		t.Fatalf("redo = %#v", redo)
	}
	if _, err := os.Stat(filepath.Join(dir, "pre-a.txt")); err != nil {
		t.Fatalf("redo did not reapply the rename: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "redo")
	if code != ExitRuntime || !strings.Contains(stderr, "no undone journals") {
		t.Fatalf("empty redo exit = %d (stderr %q)", code, stderr)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "undo")
	if code != ExitRuntime || !strings.Contains(stderr, "no undo journals") {
		t.Fatalf("empty undo exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runCLI(t, "-c", "batch", "undo", "--id", "missing")
	if code != ExitRuntime || !strings.Contains(stderr, "not found") {
		t.Fatalf("missing id exit = %d (stderr %q)", code, stderr)
	}
}

func TestNewApplyEndsTheRedoChain(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "a.txt")
	second := filepath.Join(dir, "b.txt")
	mustWrite(t, first, []byte("x"))
	mustWrite(t, second, []byte("x"))

	code, _, stderr := runCLI(t, "-c", "batch", "rename", first, "--prefix", "pre-", "--apply")
	if code != ExitOK {
		t.Fatalf("first apply exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runCLI(t, "-c", "batch", "undo")
	if code != ExitOK {
		t.Fatalf("undo exit = %d (stderr %q)", code, stderr)
	}
	code, _, stderr = runCLI(t, "-c", "batch", "rename", second, "--prefix", "pre-", "--apply")
	if code != ExitOK {
		t.Fatalf("second apply exit = %d (stderr %q)", code, stderr)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "redo")
	if code != ExitRuntime || !strings.Contains(stderr, "no undone journals") {
		t.Fatalf("redo across a newer batch exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatalf("redo changed the restored file: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pre-b.txt")); err != nil {
		t.Fatalf("second apply missing: %v", err)
	}
}

func TestBatchRenameConflictsAndNumbering(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "a.txt")
	mustWrite(t, source, []byte("x"))
	blocker := filepath.Join(dir, "pre-a.txt")
	mustWrite(t, blocker, []byte("y"))

	code, stdout, stderr := runCLI(t, "-c", "batch", "rename", source, "--prefix", "pre-", "--apply", "--json")
	if code != ExitRuntime {
		t.Fatalf("conflict exit = %d (stderr %q)", code, stderr)
	}
	plan := decodeData[batchPlanData](t, stdout)
	if plan.Conflict != 1 || plan.Applied {
		t.Fatalf("plan = %#v", plan)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal("conflicting apply changed the source")
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "rename", source, "--prefix", "pre-", "--policy", "skip", "--apply", "--json")
	if code != ExitOK {
		t.Fatalf("skip exit = %d (stderr %q)", code, stderr)
	}
	if plan := decodeData[batchPlanData](t, stdout); plan.Skip != 1 {
		t.Fatalf("skip plan = %#v", plan)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatal("skip changed a conflicting file")
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "rename", source,
		"--number", "--number-start", "1", "--number-padding", "2", "--number-position", "prefix", "--apply", "--json")
	if code != ExitOK {
		t.Fatalf("number exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "01 a.txt")); err != nil {
		t.Fatalf("numbered file missing: %v", err)
	}
	if plan := decodeData[batchPlanData](t, stdout); plan.OK != 1 {
		t.Fatalf("number plan = %#v", plan)
	}
}

func TestBatchMoveRulesAndUndo(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	log := filepath.Join(dir, "run.log")
	text := filepath.Join(dir, "notes.txt")
	mustWrite(t, log, []byte("x"))
	mustWrite(t, text, []byte("x"))

	code, stdout, stderr := runCLI(t, "-c", "batch", "move", log, text,
		"--rule", "*.log=logs/${name}${ext}",
		"--rule", "*=archive/${name}${ext}",
		"--create-dirs", "--json")
	if code != ExitOK {
		t.Fatalf("plan exit = %d (stderr %q)", code, stderr)
	}
	plan := decodeData[batchPlanData](t, stdout)
	if plan.OK != 2 {
		t.Fatalf("plan = %#v", plan)
	}
	if _, err := os.Stat(log); err != nil {
		t.Fatal("plan moved a file")
	}

	code, _, stderr = runCLI(t, "-c", "batch", "move", log, text,
		"--rule", "*.log=logs/${name}${ext}",
		"--rule", "*=archive/${name}${ext}",
		"--create-dirs", "--apply")
	if code != ExitOK {
		t.Fatalf("apply exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(filepath.Join(dir, "logs", "run.log")); err != nil {
		t.Fatalf("log destination missing: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "archive", "notes.txt")); err != nil {
		t.Fatalf("archive destination missing: %v", err)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "undo")
	if code != ExitOK {
		t.Fatalf("undo exit = %d (stderr %q)", code, stderr)
	}
	if _, err := os.Stat(log); err != nil {
		t.Fatalf("undo did not restore the log: %v", err)
	}
	if _, err := os.Stat(text); err != nil {
		t.Fatalf("undo did not restore the text: %v", err)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "move", log,
		"--rule", "*.bin=bin/${name}${ext}", "--json")
	if code != ExitOK {
		t.Fatalf("unmatched exit = %d (stderr %q)", code, stderr)
	}
	if plan := decodeData[batchPlanData](t, stdout); plan.Unmatched != 1 {
		t.Fatalf("unmatched plan = %#v", plan)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "move", log)
	if code != ExitUsage || !strings.Contains(stderr, "--rule") {
		t.Fatalf("no rules exit = %d (stderr %q)", code, stderr)
	}
}

func TestBatchMoveOverwriteAndPrune(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	source := filepath.Join(dir, "source.txt")
	destination := filepath.Join(dir, "target.txt")
	mustWrite(t, source, []byte("source"))
	mustWrite(t, destination, []byte("target"))

	code, stdout, stderr := runCLI(t, "-c", "batch", "move", source,
		"--rule", "source.txt=target.txt", "--policy", "overwrite", "--json")
	if code != ExitOK {
		t.Fatalf("plan exit = %d (stderr %q)", code, stderr)
	}
	if plan := decodeData[batchPlanData](t, stdout); plan.Overwrite != 1 {
		t.Fatalf("plan = %#v", plan)
	}
	if data, _ := os.ReadFile(destination); string(data) != "target" {
		t.Fatal("plan overwrote the destination")
	}

	code, _, stderr = runCLI(t, "-c", "batch", "move", source,
		"--rule", "source.txt=target.txt", "--policy", "overwrite", "--apply")
	if code != ExitOK {
		t.Fatalf("apply exit = %d (stderr %q)", code, stderr)
	}
	if data, err := os.ReadFile(destination); err != nil || string(data) != "source" {
		t.Fatalf("destination = %q %v", data, err)
	}

	for index := 0; index < 2; index++ {
		file := filepath.Join(dir, "prune-"+string(rune('a'+index))+".txt")
		mustWrite(t, file, []byte("x"))
		code, _, stderr = runCLI(t, "-c", "batch", "rename", file, "--prefix", "p-", "--apply")
		if code != ExitOK {
			t.Fatalf("prune apply %d exit = %d (stderr %q)", index, code, stderr)
		}
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "prune", "--keep", "2", "--json")
	if code != ExitOK {
		t.Fatalf("prune exit = %d (stderr %q)", code, stderr)
	}
	pruned := decodeData[struct {
		Keep    int      `json:"keep"`
		Removed []string `json:"removed"`
	}](t, stdout)
	if pruned.Keep != 2 {
		t.Fatalf("keep = %d", pruned.Keep)
	}

	code, stdout, stderr = runCLI(t, "-c", "batch", "list", "--json")
	if code != ExitOK {
		t.Fatalf("list exit = %d (stderr %q)", code, stderr)
	}
	if list := decodeData[batchListData](t, stdout); list.Total != 2 {
		t.Fatalf("journals after prune = %d", list.Total)
	}

	code, _, stderr = runCLI(t, "-c", "batch", "prune", "--keep", "-1")
	if code != ExitUsage || !strings.Contains(stderr, "--keep") {
		t.Fatalf("negative keep exit = %d (stderr %q)", code, stderr)
	}
}

func TestBatchRenameFromJSONPaths(t *testing.T) {
	useBatchState(t)
	dir := t.TempDir()
	first := filepath.Join(dir, "one.txt")
	second := filepath.Join(dir, "two.txt")
	mustWrite(t, first, []byte("x"))
	mustWrite(t, second, []byte("x"))

	payload, err := json.Marshal(map[string]any{
		"schema": "digo.cli/v1",
		"data":   map[string]any{"paths": []string{first, second}},
	})
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := ExecuteWithInput(t, string(payload), "-c", "batch", "rename", "--from", "-", "--suffix", "-old", "--json")
	if code != ExitOK {
		t.Fatalf("exit = %d (stderr %q)", code, stderr)
	}
	plan := decodeData[batchPlanData](t, stdout)
	if plan.OK != 2 || !plan.DryRun {
		t.Fatalf("plan = %#v", plan)
	}
	if _, err := os.Stat(first); err != nil {
		t.Fatal("plan changed a file")
	}
}
