package screens

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/batch"
)

func TestPopupScrollWindowAndKeys(t *testing.T) {
	var scroll popupScroll
	body := make([]string, 30)
	for index := range body {
		body[index] = fmt.Sprintf("row %d", index)
	}
	scroll.measure(len(body), 10)
	if got := scroll.window(body); len(got) != 10 || got[0] != "row 0" {
		t.Fatalf("first window = %v", got)
	}
	if label := scroll.label(); !strings.Contains(label, "1-10 of 30") {
		t.Fatalf("label = %q", label)
	}

	if !scroll.handleKey(tea.KeyMsg{Type: tea.KeyPgDown}) {
		t.Fatal("pgdown was not consumed")
	}
	if got := scroll.window(body); got[0] != "row 10" {
		t.Fatalf("pgdown window starts at %q", got[0])
	}

	scroll.end()
	if got := scroll.window(body); got[len(got)-1] != "row 29" {
		t.Fatalf("end window = %v", got)
	}
	if label := scroll.label(); !strings.Contains(label, "21-30 of 30") {
		t.Fatalf("end label = %q", label)
	}

	scroll.home()
	if got := scroll.window(body); got[0] != "row 0" {
		t.Fatalf("home window starts at %q", got[0])
	}

	scroll.scroll(-5)
	if scroll.offset != 0 {
		t.Fatalf("negative scroll left offset %d", scroll.offset)
	}

	scroll.follow(25)
	if off := scroll.offset; off != 16 {
		t.Fatalf("follow offset = %d, want 16", off)
	}
	if got := scroll.window(body); got[0] != "row 16" || got[len(got)-1] != "row 25" {
		t.Fatalf("follow window = %q..%q", got[0], got[len(got)-1])
	}

	scroll.measure(len(body), 40)
	if label := scroll.label(); label != "" {
		t.Fatalf("a body that fits still shows %q", label)
	}
}

// selectedFiles creates count small text files and returns their paths.
func selectedFiles(t *testing.T, root string, count int) []string {
	t.Helper()
	paths := make([]string, 0, count)
	for index := 0; index < count; index++ {
		path := filepath.Join(root, fmt.Sprintf("holiday-%02d.jpg", index))
		writeExplorerFile(t, path, "x")
		paths = append(paths, path)
	}
	return paths
}

func TestRenameDialogScrollsTallBody(t *testing.T) {
	root := t.TempDir()
	dialog := newRenameDialog(root, selectedFiles(t, root, 50))
	dialog.pattern = "holiday"
	dialog.replacement = "trip"
	dialog.rebuild()
	if dialog.planErr != nil || len(dialog.plan.Changes) != 50 {
		t.Fatalf("plan = %d changes, %v", len(dialog.plan.Changes), dialog.planErr)
	}

	styles := testStyles()
	for _, height := range []int{24, 40, 80} {
		lines := strings.Split(dialog.view(styles, 110, height), "\n")
		if len(lines) > height {
			t.Fatalf("height %d rendered %d lines", height, len(lines))
		}
		if !strings.Contains(lines[1], "Batch rename") {
			t.Fatalf("height %d lost the title: %q", height, lines[1])
		}
		if !strings.Contains(lines[len(lines)-2], "[apply]") {
			t.Fatalf("height %d lost the pinned action bar: %q", height, lines[len(lines)-2])
		}
	}

	first := dialog.view(styles, 110, 24)
	if !strings.Contains(first, "1-") || !strings.Contains(first, "pgup/pgdown") {
		t.Fatalf("tall body has no range label:\n%s", first)
	}
	dialog.scroll.handleKey(tea.KeyMsg{Type: tea.KeyPgDown})
	scrolled := dialog.view(styles, 110, 24)
	if scrolled == first {
		t.Fatal("pgdown did not scroll the body")
	}
	if !strings.Contains(scrolled, "Batch rename") || !strings.Contains(scrolled, "[apply]") {
		t.Fatalf("scrolling unpinned the header or footer:\n%s", scrolled)
	}
}

func TestMoveDialogScrollsTallBody(t *testing.T) {
	root := t.TempDir()
	dialog := newMoveDialog(root, selectedFiles(t, root, 40))
	rules := make([]batch.MoveRule, 0, 30)
	for index := 0; index < 30; index++ {
		rules = append(rules, batch.MoveRule{
			Name:        fmt.Sprintf("rule %d", index),
			Pattern:     fmt.Sprintf("holiday-%02d*", index),
			Destination: fmt.Sprintf("%d/", index),
			CreateDirs:  true,
		})
	}
	dialog.rules = rules
	dialog.policy = batch.MoveAbort
	dialog.rebuild()

	styles := testStyles()
	view := dialog.view(styles, 120, 24)
	lines := strings.Split(view, "\n")
	if len(lines) > 24 {
		t.Fatalf("height 24 rendered %d lines", len(lines))
	}
	if !strings.Contains(lines[1], "Batch move") || !strings.Contains(lines[len(lines)-2], "[move]") {
		t.Fatalf("tall move dialog lost its pinned parts:\n%s", view)
	}

	dialog.scroll.handleKey(tea.KeyMsg{Type: tea.KeyCtrlEnd})
	scrolled := dialog.view(styles, 120, 24)
	if scrolled == view {
		t.Fatal("ctrl+end did not scroll the body")
	}
	if !strings.Contains(scrolled, "Batch move") {
		t.Fatalf("ctrl+end unpinned the title:\n%s", scrolled)
	}
}

func TestPopupWheelScrollsOnlyThePopup(t *testing.T) {
	root := t.TempDir()
	dialog := newRenameDialog(root, selectedFiles(t, root, 50))
	dialog.pattern = "holiday"
	dialog.replacement = "trip"
	dialog.rebuild()
	styles := testStyles()
	box := dialog.view(styles, 110, 24)

	before := dialog.scroll.offset
	if !popupWheel(&dialog.scroll, box, 110, 24, MouseEvent{X: 55, Y: 10, Wheel: 1}) {
		t.Fatal("wheel over the popup was not consumed")
	}
	if dialog.scroll.offset == before {
		t.Fatal("wheel over the popup did not scroll")
	}
	if popupWheel(&dialog.scroll, box, 110, 24, MouseEvent{X: 0, Y: 0, Wheel: 0}) {
		t.Fatal("a click was reported as a wheel")
	}
}
