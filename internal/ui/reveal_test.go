package ui

import (
	"os"
	"path/filepath"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/screens"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

func TestRevealInExplorerSwitchesTab(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "notes.txt")
	if err := os.WriteFile(target, []byte("alpha"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	model := New(Options{
		StartPath:   root,
		StartScreen: screens.Overview,
		Styles:      theme.NewStyles(theme.Default()),
	})
	updated, _ := model.Update(screens.RevealInExplorer{Path: target})
	model = updated.(Model)

	if got := model.activeID(); got != screens.Explorer {
		t.Fatalf("active = %q, want explorer", got)
	}
	if view := model.View(); view == "" {
		t.Fatal("explorer view is empty")
	}
}

var _ tea.Model = Model{}
