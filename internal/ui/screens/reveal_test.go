package screens

import (
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/analyzer"
)

func TestExplorerLocateFocusesPath(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")
	writeExplorerFile(t, target, "alpha")

	screen := NewExplorer(ExplorerOptions{Root: t.TempDir()}).(FileExplorer)
	next, _ := screen.Locate(target)
	located, ok := next.(FileExplorer)
	if !ok {
		t.Fatalf("Locate returned %T", next)
	}
	if !samePath(located.state.cwd, root) {
		t.Fatalf("cwd = %q, want %q", located.state.cwd, root)
	}
	entry, ok := located.state.current()
	if !ok || !samePath(entry.Path, target) {
		t.Fatalf("cursor = %#v, want %q", entry, target)
	}
}

func TestOverviewShowInExplorer(t *testing.T) {
	screen := NewOverview(OverviewOptions{Root: t.TempDir()}).(OverviewScreen)
	screen.state.lines = []overviewLine{{text: "a.txt", path: "/tmp/project/a.txt"}}
	screen.state.cursor = 0

	_, command := screen.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	if command == nil {
		t.Fatal("ctrl+o returned no command")
	}
	request, ok := command().(RevealInExplorer)
	if !ok || request.Path != "/tmp/project/a.txt" {
		t.Fatalf("request = %#v", command())
	}
}

func TestDuplicatesShowInExplorer(t *testing.T) {
	finder := NewDuplicates(DuplicateOptions{}).(DuplicateFinder)
	finder.state.apply(duplicateEvent{result: &analyzer.DuplicateResult{
		Groups: []analyzer.DuplicateGroup{{
			Size: 10,
			Files: []analyzer.DuplicateFile{
				{Path: "/tmp/project/a.txt", Name: "a.txt", Size: 10},
				{Path: "/tmp/project/b.txt", Name: "b.txt", Size: 10},
			},
		}},
	}})
	for index, row := range finder.state.rows {
		if row.file >= 0 {
			finder.state.cursor = index
			break
		}
	}

	_, command := finder.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	if command == nil {
		t.Fatal("ctrl+o returned no command")
	}
	request, ok := command().(RevealInExplorer)
	if !ok || request.Path != "/tmp/project/a.txt" {
		t.Fatalf("request = %#v", command())
	}
}

func TestTempShowInExplorer(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "draft.tmp"), "temp")

	screen := NewTemp(TempOptions{Root: root, UseBuiltinPatterns: true})
	screen, command := screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'s'}})
	for steps := 0; steps < 400 && command != nil; steps++ {
		screen, command = screen.Update(command())
	}
	finder := screen.(TempFinder)
	for index, row := range finder.state.rows {
		if row.item >= 0 {
			finder.state.cursor = index
			break
		}
	}

	_, command = finder.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	if command == nil {
		t.Fatal("ctrl+o returned no command")
	}
	request, ok := command().(RevealInExplorer)
	if !ok || request.Path == "" {
		t.Fatalf("request = %#v", command())
	}
}
