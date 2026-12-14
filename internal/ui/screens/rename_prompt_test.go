package screens

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/batch"
)

func TestExplorerBatchRenameAndUndo(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, "holiday.jpg")
	writeExplorerFile(t, oldPath, "photo")

	screen := NewExplorer(ExplorerOptions{Root: root})
	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	finder := screen.(FileExplorer)
	if finder.state.rename == nil {
		t.Fatal("n did not open the rename dialog")
	}
	view := screen.View(testStyles(), 100, 30)
	for _, want := range []string{"Batch rename", "Preview", "holiday.jpg"} {
		if !strings.Contains(view, want) {
			t.Fatalf("view missing %q:\n%s", want, view)
		}
	}

	dialog := finder.state.rename
	dialog.pattern = "holiday"
	dialog.replacement = "trip"
	dialog.rebuild()
	if dialog.planErr != nil {
		t.Fatalf("plan: %v", dialog.planErr)
	}
	if got := filepath.Base(dialog.plan.Changes[0].New); got != "trip.jpg" {
		t.Fatalf("preview new = %q", got)
	}

	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	finder = screen.(FileExplorer)
	if finder.state.lastRename == nil || len(finder.state.lastRename.Done) != 1 {
		t.Fatalf("rename result = %+v", finder.state.lastRename)
	}
	if _, err := os.Stat(filepath.Join(root, "trip.jpg")); err != nil {
		t.Fatalf("renamed file missing: %v", err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("old file still exists")
	}

	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	finder = screen.(FileExplorer)
	if finder.state.lastRename != nil {
		t.Fatal("undo did not clear the session result")
	}
	if _, err := os.Stat(oldPath); err != nil {
		t.Fatalf("undo did not restore the original name: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "trip.jpg")); !os.IsNotExist(err) {
		t.Fatal("renamed file still exists after undo")
	}

	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyCtrlR})
	finder = screen.(FileExplorer)
	if finder.state.lastRename == nil || len(finder.state.lastRename.Done) != 1 {
		t.Fatalf("redo result = %+v", finder.state.lastRename)
	}
	if _, err := os.Stat(filepath.Join(root, "trip.jpg")); err != nil {
		t.Fatalf("redo did not reapply the rename: %v", err)
	}
	if _, err := os.Stat(oldPath); !os.IsNotExist(err) {
		t.Fatal("the old name reappeared after redo")
	}
}

func TestExplorerBatchRenameConflictAborts(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "a.txt")
	taken := filepath.Join(root, "b.txt")
	writeExplorerFile(t, source, "a")
	writeExplorerFile(t, taken, "b")

	screen := NewExplorer(ExplorerOptions{Root: root})
	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'n'}})
	finder := screen.(FileExplorer)
	dialog := finder.state.rename
	dialog.pattern = "a"
	dialog.replacement = "b"
	dialog.rebuild()
	if dialog.plan.Conflicts() != 1 {
		t.Fatalf("conflicts = %d, want 1", dialog.plan.Conflicts())
	}

	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	finder = screen.(FileExplorer)
	if finder.state.rename == nil {
		t.Fatal("abort closed the dialog")
	}
	if !strings.Contains(finder.state.rename.status, "conflicts") {
		t.Fatalf("status = %q", finder.state.rename.status)
	}
	if _, err := os.Stat(source); err != nil {
		t.Fatalf("source disappeared: %v", err)
	}
}

func TestExplorerUndoUsesTheNewestBatch(t *testing.T) {
	root := t.TempDir()
	movedFile := filepath.Join(root, "a.txt")
	renamedFile := filepath.Join(root, "b.txt")
	writeExplorerFile(t, movedFile, "a")
	writeExplorerFile(t, renamedFile, "b")

	screen := NewExplorer(ExplorerOptions{Root: root})
	finder := screen.(FileExplorer)

	plan, err := batch.PlanMove([]string{movedFile}, batch.MoveOptions{
		Root:  root,
		Rules: []batch.MoveRule{{Pattern: "*", Destination: "sub/", CreateDirs: true}},
	}, time.Now())
	if err != nil {
		t.Fatalf("PlanMove: %v", err)
	}
	moved, err := plan.Apply(false)
	if err != nil {
		t.Fatalf("Apply move: %v", err)
	}
	finder.state.lastMove = &moved

	dialog := newRenameDialog(root, []string{renamedFile})
	dialog.pattern = "b"
	dialog.replacement = "c"
	dialog.rebuild()
	dialog.result, dialog.applyErr = dialog.plan.Apply()
	finder.state.rename = dialog
	screen, _ = finder.finishRename()
	finder = screen.(FileExplorer)
	if finder.state.lastMove != nil {
		t.Fatal("a newer rename kept the older move on the undo slot")
	}

	_, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'u'}})
	if _, err := os.Stat(renamedFile); err != nil {
		t.Fatalf("undo reversed the older move instead of the newer rename: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "sub", "a.txt")); err != nil {
		t.Fatalf("undo also reversed the older move: %v", err)
	}
}
