package screens

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/keymap"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// runScreenCommand runs a command tree and feeds every produced message back
// into the screen. Preview loads are asynchronous, so tests that only press a
// key would otherwise never see the loaded data.
func runScreenCommand(t *testing.T, screen Screen, command tea.Cmd) Screen {
	t.Helper()
	if command == nil {
		return screen
	}
	msg := command()
	switch typed := msg.(type) {
	case nil:
		return screen
	case tea.BatchMsg:
		for _, sub := range typed {
			screen = runScreenCommand(t, screen, sub)
		}
		return screen
	default:
		next, _ := screen.Update(msg)
		return next
	}
}

func pressPreviewKey(t *testing.T, screen Screen, key tea.KeyMsg) Screen {
	t.Helper()
	next, command := screen.Update(key)
	return runScreenCommand(t, next, command)
}

func TestLoadPreviewText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "notes.txt")
	if err := os.WriteFile(path, []byte("alpha\n\tindented\x01 line\nlast\r\n"), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	data := loadPreview(path, 0)
	if data.kind != "text" {
		t.Fatalf("kind = %q, want text", data.kind)
	}
	if data.truncated {
		t.Fatal("small file was marked truncated")
	}
	joined := strings.Join(data.lines, "\n")
	for _, want := range []string{"alpha", "    indented line", "last"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("preview missing %q:\n%s", want, joined)
		}
	}
	if strings.Contains(joined, "\x01") || strings.Contains(joined, "\t") {
		t.Fatalf("control characters survived:\n%q", joined)
	}
}

func TestLoadPreviewTruncatesLargeText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "big.txt")
	content := strings.Repeat("0123456789abcdef\n", 1024)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	data := loadPreview(path, 1024)
	if data.kind != "text" {
		t.Fatalf("kind = %q, want text", data.kind)
	}
	if !data.truncated {
		t.Fatal("large file was not marked truncated")
	}
	joined := strings.Join(data.lines, "\n")
	if !strings.Contains(joined, "[preview limited to") {
		t.Fatalf("truncation notice missing:\n%s", joined)
	}
	total := 0
	for _, line := range data.lines {
		total += len(line)
	}
	// The note and newlines add a little; the body must stay near the cap.
	if total > 2048 {
		t.Fatalf("preview kept %d bytes, want roughly the 1024-byte cap", total)
	}
}

func TestLoadPreviewBinaryShowsInfo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.bin")
	if err := os.WriteFile(path, []byte{0x00, 0x01, 0x02, 0x03, 0x00, 0xff}, 0o644); err != nil {
		t.Fatalf("write: %v", err)
	}

	data := loadPreview(path, 0)
	if data.kind != "binary" {
		t.Fatalf("kind = %q, want binary", data.kind)
	}
	joined := strings.Join(data.lines, "\n")
	for _, want := range []string{"Name", "Size", "No text preview"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("file info missing %q:\n%s", want, joined)
		}
	}
}

func TestLoadPreviewDirectorySummary(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	writeExplorerFile(t, filepath.Join(root, "b.txt"), "beta")
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}

	data := loadPreview(root, 0)
	if data.kind != "directory" {
		t.Fatalf("kind = %q, want directory", data.kind)
	}
	joined := strings.Join(data.lines, "\n")
	for _, want := range []string{"3 entries", "2 files", "1 directory", "a.txt", "b.txt", "nested/"} {
		if !strings.Contains(joined, want) {
			t.Fatalf("directory preview missing %q:\n%s", want, joined)
		}
	}
}

func TestExplorerPreviewToggleLoadsAndScrolls(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), strings.Repeat("line\n", 60))
	screen := NewExplorer(ExplorerOptions{Root: root, PreviewWidth: 40})

	view := screen.View(testStyles(), 100, 20)
	if strings.Contains(view, "Preview ·") {
		t.Fatal("preview started open")
	}

	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	view = screen.View(testStyles(), 100, 20)
	for _, want := range []string{"Preview ·", "text", "a.txt", "line"} {
		if !strings.Contains(view, want) {
			t.Fatalf("preview missing %q:\n%s", want, view)
		}
	}
	if !strings.Contains(view, "/61") {
		t.Fatalf("preview did not report its line range:\n%s", view)
	}

	// Focus the panel and scroll with the keyboard.
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyCtrlP})
	explorer := screen.(FileExplorer)
	if !explorer.state.preview.focused {
		t.Fatal("ctrl+p did not focus the preview")
	}
	for index := 0; index < 5; index++ {
		screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	}
	if explorer.state.preview.scroll != 5 {
		t.Fatalf("scroll = %d, want 5", explorer.state.preview.scroll)
	}

	// esc returns the keyboard to the listing, p hides the panel.
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyEsc})
	if screen.(FileExplorer).state.preview.focused {
		t.Fatal("esc did not unfocus the preview")
	}
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	if screen.(FileExplorer).state.preview.visible {
		t.Fatal("p did not hide the preview")
	}
}

func TestExplorerPreviewMouseFocusesAndUnfocuses(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	screen := NewExplorer(ExplorerOptions{Root: root, PreviewWidth: 30})
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})

	board := screen.(FileExplorer)
	next, _ := board.HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: 80, Y: 5, Button: MouseButtonLeft,
	})
	if !next.(FileExplorer).state.preview.focused {
		t.Fatal("clicking the preview did not focus it")
	}
	next, _ = next.(FileExplorer).HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: 10, Y: 5, Button: MouseButtonLeft,
	})
	if next.(FileExplorer).state.preview.focused {
		t.Fatal("clicking the listing did not unfocus the preview")
	}
}

func TestExplorerPreviewYieldsToDockedTerminal(t *testing.T) {
	screen, manager, _ := terminalExplorer(t, "right")
	defer manager.CloseAll()

	screen = updateExplorer(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'t'}})
	explorer := screen.(FileExplorer)
	explorer.state.preview.visible = true

	if _, ok := explorer.previewPanelSplit(100, 30); ok {
		t.Fatal("preview split while a docked terminal is visible")
	}
	view := screen.View(testStyles(), 100, 30)
	if strings.Contains(view, "Preview ·") {
		t.Fatalf("preview drew over the docked terminal:\n%s", view)
	}
}

func TestExplorerPreviewFollowsCursor(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	writeExplorerFile(t, filepath.Join(root, "b.txt"), "beta")
	screen := NewExplorer(ExplorerOptions{Root: root, PreviewWidth: 30})
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
	view := screen.View(testStyles(), 100, 20)
	if !strings.Contains(view, "alpha") {
		t.Fatalf("preview did not show the first file:\n%s", view)
	}

	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	view = screen.View(testStyles(), 100, 20)
	if !strings.Contains(view, "beta") || strings.Contains(view, "alpha") {
		t.Fatalf("preview did not follow the cursor:\n%s", view)
	}
}

func TestExplorerPreviewFocusChordOpensWhenHidden(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	screen := NewExplorer(ExplorerOptions{Root: root, PreviewWidth: 30})

	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyCtrlP})
	explorer := screen.(FileExplorer)
	if !explorer.state.preview.visible || !explorer.state.preview.focused {
		t.Fatal("ctrl+p did not open and focus a hidden preview")
	}
}

func TestPreviewWrappedLinesWrapToggle(t *testing.T) {
	state := &previewState{data: previewData{
		kind:  "text",
		lines: []string{strings.Repeat("word ", 20), "second"},
	}}

	noWrap := state.wrappedLines(20, false)
	if len(noWrap) != 2 {
		t.Fatalf("no-wrap rows = %d, want 2", len(noWrap))
	}
	if !strings.Contains(noWrap[0], "…") {
		t.Fatalf("no-wrap line was not truncated: %q", noWrap[0])
	}
	if len(state.lineNumbers) != 2 || state.lineNumbers[0] != 1 || state.lineNumbers[1] != 2 {
		t.Fatalf("no-wrap line numbers = %v", state.lineNumbers)
	}

	wrapped := state.wrappedLines(20, true)
	if len(wrapped) <= len(noWrap) {
		t.Fatalf("wrap rows = %d, want more than %d", len(wrapped), len(noWrap))
	}
	if len(state.lineNumbers) != len(wrapped) {
		t.Fatalf("line numbers = %d, rows = %d", len(state.lineNumbers), len(wrapped))
	}
	if state.lineNumbers[0] != 1 || state.lineNumbers[1] != 0 {
		t.Fatalf("wrapped line numbers = %v, want 1 then continuation 0", state.lineNumbers[:2])
	}
}

func TestExplorerPreviewLineNumbersAndWordWrapOptions(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha\n"+strings.Repeat("word ", 20))

	plain := NewExplorer(ExplorerOptions{
		Root: root, PreviewEnabled: true, PreviewWidth: 40,
	})
	plain = runScreenCommand(t, plain, plain.(FileExplorer).syncPreview())
	view := plain.View(testStyles(), 100, 20)
	if strings.Contains(view, " 1 alpha") {
		t.Fatalf("line numbers showed with the option off:\n%s", view)
	}

	numbered := NewExplorer(ExplorerOptions{
		Root: root, PreviewEnabled: true, PreviewWidth: 40, PreviewLineNumbers: true,
	})
	numbered = runScreenCommand(t, numbered, numbered.(FileExplorer).syncPreview())
	view = numbered.View(testStyles(), 100, 20)
	if !strings.Contains(view, " 1 alpha") {
		t.Fatalf("line numbers missing:\n%s", view)
	}
}

func TestExplorerPreviewConfigValues(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")

	screen := NewExplorer(ExplorerOptions{
		Root:           root,
		Keys:           keymap.Default(),
		PreviewEnabled: true,
		PreviewWidth:   25,
	})
	screen = runScreenCommand(t, screen, screen.(FileExplorer).syncPreview())
	view := screen.View(testStyles(), 120, 20)
	if !strings.Contains(view, "Preview ·") {
		t.Fatalf("preview_enabled did not open the panel:\n%s", view)
	}
	if width, ok := screen.(FileExplorer).previewPanelSplit(120, 20); !ok || width != 30 {
		t.Fatalf("panel width = %d (%v), want 30", width, ok)
	}
}

func TestExplorerPreviewHighlightsGoFile(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "main.go"), "package main\n\nfunc main() {}\n")
	screen := NewExplorer(ExplorerOptions{
		Root:          root,
		PreviewWidth:  60,
		PreviewSyntax: true,
		Palette:       theme.Dark,
	})
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})

	view := screen.View(testStyles(), 120, 20)
	if !strings.Contains(view, "text · Go") {
		t.Fatalf("preview did not name the language:\n%s", view)
	}
	for _, want := range []string{"package main", "func main"} {
		if !strings.Contains(view, want) {
			t.Fatalf("preview missing %q:\n%s", want, view)
		}
	}
	explorer := screen.(FileExplorer)
	if explorer.state.preview.data.language != "Go" {
		t.Fatalf("language = %q, want Go", explorer.state.preview.data.language)
	}
}

func TestExplorerPreviewSyntaxOffKeepsPlainText(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "main.go"), "package main\n")
	screen := NewExplorer(ExplorerOptions{Root: root, PreviewWidth: 60, Palette: theme.Dark})
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})

	view := screen.View(testStyles(), 120, 20)
	if strings.Contains(view, "text · Go") {
		t.Fatalf("syntax highlighting ran while disabled:\n%s", view)
	}
}

func TestExplorerPreviewRecolorsOnThemeChange(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "main.go"), "package main\n")
	screen := NewExplorer(ExplorerOptions{
		Root:          root,
		PreviewWidth:  60,
		PreviewSyntax: true,
		Palette:       theme.Dark,
	})
	screen = pressPreviewKey(t, screen, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})

	_ = screen.View(testStyles(), 120, 20)
	lightStyles := theme.NewStyles(theme.Light)
	_ = screen.View(lightStyles, 120, 20)
	if got := screen.(FileExplorer).state.preview.data.preparedTheme; got != theme.Light.Name {
		t.Fatalf("prepared theme = %q, want %q", got, theme.Light.Name)
	}
}

func TestExplorerPreviewFollowsMouseClick(t *testing.T) {
	root := t.TempDir()
	first := filepath.Join(root, "a.txt")
	second := filepath.Join(root, "b.txt")
	writeExplorerFile(t, first, "alpha")
	writeExplorerFile(t, second, "beta")

	screen := NewExplorer(ExplorerOptions{Root: root, PreviewEnabled: true, PreviewWidth: 40}).(FileExplorer)
	screen = runScreenCommand(t, screen, screen.syncPreview()).(FileExplorer)
	if screen.state.preview.data.path != first {
		t.Fatalf("initial preview = %q, want %q", screen.state.preview.data.path, first)
	}

	next, command := screen.HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: 10, Y: 5, Button: MouseButtonLeft,
	})
	screen = runScreenCommand(t, next, command).(FileExplorer)
	if screen.state.preview.data.path != second {
		t.Fatalf("preview after click = %q, want %q", screen.state.preview.data.path, second)
	}
	view := screen.View(testStyles(), 100, 24)
	if !strings.Contains(view, "beta") {
		t.Fatalf("preview did not show the clicked file:\n%s", view)
	}
}
