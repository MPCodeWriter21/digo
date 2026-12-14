package screens

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MPCodeWriter21/digo-tui/internal/batch"
)

func TestRedoBatchResumesAfterPartialFailure(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "a.txt")
	second := filepath.Join(root, "b.txt")
	writeExplorerFile(t, first, "a")
	writeExplorerFile(t, second, "b")

	plan, err := batch.PlanRename([]string{first, second}, batch.RenameOptions{Root: root, Prefix: "new-"})
	if err != nil {
		t.Fatalf("PlanRename: %v", err)
	}
	applied, err := plan.Apply()
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	lastRename := &applied
	var lastMove *batch.MoveResult
	var redo batchRedo

	if outcome := undoBatch(&lastRename, &lastMove, &redo); !outcome.Performed || outcome.Count != 2 || outcome.Err != nil {
		t.Fatalf("undo = %+v", outcome)
	}
	if !redo.available() {
		t.Fatal("undo did not stage a redo")
	}

	// A reappeared target stops the second rename after the first succeeds.
	blocker := filepath.Join(root, "new-b.txt")
	writeExplorerFile(t, blocker, "blocker")

	outcome := redoBatch(&lastRename, &lastMove, &redo)
	if outcome.Err == nil {
		t.Fatal("redo overwrote a reappeared target")
	}
	if outcome.Count != 1 {
		t.Fatalf("partial redo count = %d, want 1", outcome.Count)
	}
	if lastRename == nil || len(lastRename.Done) != 1 {
		t.Fatalf("partial redo left %+v", lastRename)
	}
	if !redo.available() {
		t.Fatal("the unprocessed rename was not pushed back for another redo")
	}
	if data, err := os.ReadFile(blocker); err != nil || string(data) != "blocker" {
		t.Fatalf("blocker changed: %q, %v", data, err)
	}

	if err := os.Remove(blocker); err != nil {
		t.Fatalf("remove blocker: %v", err)
	}
	outcome = redoBatch(&lastRename, &lastMove, &redo)
	if outcome.Err != nil || outcome.Count != 1 {
		t.Fatalf("resumed redo = %+v", outcome)
	}
	if _, err := os.Stat(filepath.Join(root, "new-b.txt")); err != nil {
		t.Fatalf("remainder was not redone: %v", err)
	}

	if outcome := undoBatch(&lastRename, &lastMove, &redo); !outcome.Performed || outcome.Err != nil {
		t.Fatalf("undo after redo = %+v", outcome)
	}
	if _, err := os.Stat(second); err != nil {
		t.Fatalf("undo after redo did not restore %s: %v", second, err)
	}
}

func TestRedoBatchEmptyStackReportsNothing(t *testing.T) {
	var lastRename *batch.Result
	var lastMove *batch.MoveResult
	var redo batchRedo
	if outcome := redoBatch(&lastRename, &lastMove, &redo); outcome.Performed {
		t.Fatalf("empty redo = %+v", outcome)
	}
	if redo.available() {
		t.Fatal("empty redo staged a result")
	}
}
