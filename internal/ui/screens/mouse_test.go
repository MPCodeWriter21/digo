package screens

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/MPCodeWriter21/digo-tui/internal/explorer"
	"github.com/MPCodeWriter21/digo-tui/internal/icons"
	"github.com/MPCodeWriter21/digo-tui/internal/trash"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/overlay"
)

func TestMouseListIndex(t *testing.T) {
	if index, ok := mouseListIndex(6, 4, 10, 100, 10); !ok || index != 12 {
		t.Fatalf("index = %d ok=%v", index, ok)
	}
	if _, ok := mouseListIndex(3, 4, 10, 100, 10); ok {
		t.Fatal("row above the list mapped")
	}
	if _, ok := mouseListIndex(14, 4, 10, 100, 10); ok {
		t.Fatal("row below the list mapped")
	}
	if _, ok := mouseListIndex(4, 4, 100, 100, 10); ok {
		t.Fatal("index past the row count mapped")
	}
	if _, ok := mouseListIndex(4, 4, 0, 0, 10); ok {
		t.Fatal("empty list mapped")
	}
}

func TestMouseWheelStepClamps(t *testing.T) {
	tests := map[int]int{4: 1, 16: 2, 24: 3, 80: 5}
	for height, want := range tests {
		if got := mouseWheelStep(height); got != want {
			t.Fatalf("height %d step = %d, want %d", height, got, want)
		}
	}
}

func TestOverlayPlaceClamps(t *testing.T) {
	box := "abc\ndef"
	rect := overlay.PlaceBounds(box, 20, 10, 18, 9)
	if rect.Left != 17 || rect.Top != 8 || rect.Right != 20 || rect.Bottom != 10 {
		t.Fatalf("clamped bounds = %+v", rect)
	}
	if !rect.Contains(17, 9) {
		t.Fatal("clamped box rejected its own cell")
	}
	rendered := strings.Split(ansi.Strip(overlay.Place("base", box, 20, 10, 18, 9)), "\n")
	if strings.TrimSpace(rendered[8]) != "abc" || strings.TrimSpace(rendered[9]) != "def" {
		t.Fatalf("placed rows = %q", rendered[8:])
	}
}

func TestOverlayBounds(t *testing.T) {
	box := "abc\ndef\nghi"
	bounds := overlay.Bounds(box, 20, 10)
	if bounds.Left != 8 || bounds.Top != 3 || bounds.Right != 11 || bounds.Bottom != 6 {
		t.Fatalf("bounds = %+v", bounds)
	}
	if !bounds.Contains(8, 3) || !bounds.Contains(10, 5) {
		t.Fatal("inside cell rejected")
	}
	if bounds.Contains(7, 3) || bounds.Contains(11, 3) || bounds.Contains(8, 6) {
		t.Fatal("outside cell accepted")
	}
}

func TestExplorerMouseSelectsRowAndWheelScrolls(t *testing.T) {
	screen := NewExplorer(ExplorerOptions{Root: t.TempDir()})
	finder := screen.(FileExplorer)
	finder.state.entries = []explorer.Entry{
		{Name: "a", Path: "/x/a"},
		{Name: "b", Path: "/x/b"},
		{Name: "c", Path: "/x/c"},
		{Name: "d", Path: "/x/d"},
	}

	// Row 5 is the second visible row because the list starts at line 4.
	next, _ := finder.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 2, Y: 5, Button: MouseButtonLeft})
	finder = next.(FileExplorer)
	if finder.state.cursor != 1 {
		t.Fatalf("cursor = %d, want 1", finder.state.cursor)
	}

	// Clicking below the last row keeps the cursor valid.
	next, _ = finder.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 2, Y: 12, Button: MouseButtonLeft})
	finder = next.(FileExplorer)
	if finder.state.cursor != 1 {
		t.Fatalf("click below the list moved the cursor to %d", finder.state.cursor)
	}

	next, _ = finder.HandleMouse(testStyles(), 80, 24, MouseEvent{Wheel: 1})
	finder = next.(FileExplorer)
	if finder.state.cursor != 3 {
		t.Fatalf("wheel cursor = %d, want 3", finder.state.cursor)
	}
	next, _ = finder.HandleMouse(testStyles(), 80, 24, MouseEvent{Wheel: 1})
	finder = next.(FileExplorer)
	if finder.state.cursor != 3 {
		t.Fatalf("wheel cursor = %d, want clamped 3", finder.state.cursor)
	}
}

func TestActionBarHitIsExact(t *testing.T) {
	styles := testStyles()
	actions := []Action{
		{ID: "scan", Label: "[scan]"},
		{ID: "cancel", Label: "[cancel]"},
		{ID: "min", Label: "[min size]"},
	}
	plain := ansi.Strip(func() string {
		bar, _ := renderActionBar(styles, actions, 200, "")
		return bar
	}())
	if plain != "[scan]  [cancel]  [min size]" {
		t.Fatalf("bar = %q", plain)
	}
	_, spans := renderActionBar(styles, actions, 200, "")
	for _, span := range spans {
		if got, ok := actionAt(spans, span.Start); !ok || got != span.ID {
			t.Fatalf("first cell of %s mapped to %q ok=%v", span.ID, got, ok)
		}
		if got, ok := actionAt(spans, span.End-1); !ok || got != span.ID {
			t.Fatalf("last cell of %s mapped to %q ok=%v", span.ID, got, ok)
		}
		if _, ok := actionAt(spans, span.End); ok {
			t.Fatalf("cell after %s still mapped", span.ID)
		}
	}
	if _, ok := actionAt(spans, len([]rune(plain))); ok {
		t.Fatal("bar end mapped to an action")
	}
}

func TestDuplicateScanChipStartsScan(t *testing.T) {
	screen := NewDuplicates(DuplicateOptions{Root: t.TempDir()})
	finder := screen.(DuplicateFinder)
	_, spans := renderActionBar(testStyles(), duplicateActions(false), 200, "")
	scan := spans[0]
	event := MouseEvent{X: scan.Start, Y: 3, Button: MouseButtonLeft}
	next, cmd := finder.HandleMouse(testStyles(), 80, 24, event)
	finder = next.(DuplicateFinder)
	if !finder.state.running {
		t.Fatal("scan chip did not start a scan")
	}
	if cmd == nil {
		t.Fatal("scan chip returned no command")
	}
	if finder.state.cancel != nil {
		finder.state.cancel()
	}
}

func TestTempAndStatsScanChipsStart(t *testing.T) {
	temp := NewTemp(TempOptions{Root: t.TempDir()}).(TempFinder)
	_, spans := renderActionBar(testStyles(), tempActions(false), 200, "")
	next, cmd := temp.HandleMouse(testStyles(), 80, 24, MouseEvent{X: spans[0].Start, Y: 3, Button: MouseButtonLeft})
	temp = next.(TempFinder)
	if !temp.state.running || cmd == nil {
		t.Fatal("temp scan chip did not start a scan")
	}
	if temp.state.cancel != nil {
		temp.state.cancel()
	}

	stats := NewStats(StatsOptions{Root: t.TempDir()}).(StatsScreen)
	_, spans = renderActionBar(testStyles(), statsActions(false), 200, "")
	nextStats, cmd := stats.HandleMouse(testStyles(), 80, 24, MouseEvent{X: spans[0].Start, Y: 3, Button: MouseButtonLeft})
	stats = nextStats.(StatsScreen)
	if !stats.state.running || cmd == nil {
		t.Fatal("stats scan chip did not start a scan")
	}
	if stats.state.cancel != nil {
		stats.state.cancel()
	}
}

func TestExplorerNavChipsAndContextMenu(t *testing.T) {
	finder := NewExplorer(ExplorerOptions{Root: t.TempDir()}).(FileExplorer)
	if got := renderExplorerNav(testStyles(), 100, "", false, true); !strings.Contains(ansi.Strip(got), "[back]") {
		t.Fatalf("nav bar = %q", got)
	}
	_, spans := renderActionBar(testStyles(), explorerNavItems, 100, "")
	next, _ := finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: spans[0].Start, Y: 3, Button: MouseButtonLeft})
	finder = next.(FileExplorer)
	if finder.state.status == "" {
		t.Fatal("back chip produced no status")
	}

	// A right click opens the context menu instead of navigating.
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: 10, Y: 8, Button: MouseButtonRight})
	finder = next.(FileExplorer)
	if finder.state.menu == nil {
		t.Fatal("right click did not open the context menu")
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: 1, Y: 1, Button: MouseButtonLeft})
	finder = next.(FileExplorer)
	if finder.state.menu != nil {
		t.Fatal("click outside did not close the context menu")
	}
}

func TestExplorerContextMenuClickRunsItem(t *testing.T) {
	finder := NewExplorer(ExplorerOptions{Root: t.TempDir()}).(FileExplorer)
	next, _ := finder.HandleMouse(testStyles(), 100, 30, MouseEvent{X: 4, Y: 8, Button: MouseButtonRight})
	finder = next.(FileExplorer)
	menu := finder.state.menu
	if menu == nil || menu.X != 4 || menu.Y != 8 {
		t.Fatalf("menu = %+v, want it at the clicked cell", menu)
	}

	// Bounds covers the styled popup, so item rows start one row below the
	// placed top.
	rect := menu.Bounds(testStyles(), 100, 30)
	labelRow := -1
	for index, row := range menu.rows(testStyles()) {
		if row.item >= 0 && menu.Items[row.item].ID == "refresh" {
			labelRow = index
		}
	}
	if labelRow < 0 {
		t.Fatal("refresh is missing from the menu")
	}
	clickMenu := func(x, y int) tea.Cmd {
		next, cmd := finder.HandleMouse(testStyles(), 100, 30, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
		finder = next.(FileExplorer)
		return cmd
	}

	// A click outside the placed menu closes it without running anything.
	clickMenu(rect.Left+2, rect.Bottom+1)
	if finder.state.menu != nil {
		t.Fatal("a click outside the placed menu should close it")
	}

	// Reopen and run one item; the menu closes and the command reports.
	next, _ = finder.HandleMouse(testStyles(), 100, 30, MouseEvent{X: 4, Y: 8, Button: MouseButtonRight})
	finder = next.(FileExplorer)
	clickMenu(rect.Left+2, rect.Top+1+labelRow)
	if finder.state.menu != nil {
		t.Fatal("running a menu item left the menu open")
	}
	if finder.state.status == "" {
		t.Fatal("refresh from the context menu produced no status")
	}
}

func TestExplorerSideButtonsFollowHistory(t *testing.T) {
	root := t.TempDir()
	child := filepath.Join(root, "child")
	if err := os.Mkdir(child, 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	finder := NewExplorer(ExplorerOptions{Root: root}).(FileExplorer)
	finder.state.navigate(child, root)
	if finder.state.cwd != child {
		t.Fatalf("cwd = %q", finder.state.cwd)
	}
	next, _ := finder.HandleMouse(testStyles(), 100, 30, MouseEvent{Button: MouseButtonBackward})
	finder = next.(FileExplorer)
	if finder.state.cwd != root {
		t.Fatalf("back button left cwd at %q", finder.state.cwd)
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 30, MouseEvent{Button: MouseButtonForward})
	finder = next.(FileExplorer)
	if finder.state.cwd != child {
		t.Fatalf("forward button left cwd at %q", finder.state.cwd)
	}
}

func TestDestructiveDialogClickOutsideCancels(t *testing.T) {
	finder := directoryFinder("/tree")
	finder.state.dialog = newDeleteDialog([]deleteTarget{{
		Path: "/tree/old", IsDir: true, Size: 30, SizeKnown: true,
	}})
	next, _ := finder.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 1, Y: 1, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if finder.state.dialog != nil {
		t.Fatal("click outside the delete dialog did not cancel it")
	}
}

func TestActionBarHoverIsExact(t *testing.T) {
	styles := testStyles()
	actions := []Action{
		{ID: "scan", Label: "[scan]"},
		{ID: "cancel", Label: "[cancel]"},
	}
	_, spans := renderActionBar(styles, actions, 200, "")
	for _, span := range spans {
		hover := actionBarHover(styles, actions, 200, span.Start, 3, 3, MouseEvent{Motion: true})
		if hover != span.ID {
			t.Fatalf("hover at %d = %q, want %q", span.Start, hover, span.ID)
		}
	}
	if got := actionBarHover(styles, actions, 200, 1, 4, 3, MouseEvent{Motion: true}); got != "" {
		t.Fatalf("hover off the action row = %q", got)
	}
	if got := actionBarHover(styles, actions, 200, spans[0].Start, 3, 3, MouseEvent{Button: MouseButtonLeft}); got != "" {
		t.Fatalf("a press produced hover %q", got)
	}
}

func TestExplorerHoverTintsRowsWithoutMovingCursor(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	writeExplorerFile(t, filepath.Join(root, "b.txt"), "beta")

	screen := NewExplorer(ExplorerOptions{Root: root, PreviewEnabled: false}).(FileExplorer)
	before := screen.state.cursor
	next, command := screen.HandleMouse(testStyles(), 100, 24, MouseEvent{X: 5, Y: 5, Motion: true})
	screen = next.(FileExplorer)
	if command != nil {
		t.Fatal("hover returned a command")
	}
	if screen.state.hoverRow != 1 {
		t.Fatalf("hover row = %d, want 1", screen.state.hoverRow)
	}
	if screen.state.cursor != before {
		t.Fatalf("hover moved the cursor from %d to %d", before, screen.state.cursor)
	}
	view := screen.View(testStyles(), 100, 24)
	if !strings.Contains(view, "b.txt") {
		t.Fatal("hovered row is not rendered")
	}

	next, _ = screen.HandleMouse(testStyles(), 100, 24, MouseEvent{X: 5, Y: 20, Motion: true})
	screen = next.(FileExplorer)
	if screen.state.hoverRow != -1 {
		t.Fatalf("hover outside the list = %d, want -1", screen.state.hoverRow)
	}
}

func TestExplorerNavChipHover(t *testing.T) {
	screen := NewExplorer(ExplorerOptions{Root: t.TempDir()}).(FileExplorer)
	_, spans := renderActionBar(testStyles(), explorerNavItems, 100, "")
	next, _ := screen.HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: spans[1].Start, Y: 3, Motion: true,
	})
	screen = next.(FileExplorer)
	if screen.state.hoverAction != explorerNavItems[1].ID {
		t.Fatalf("hover chip = %q, want %q", screen.state.hoverAction, explorerNavItems[1].ID)
	}
	next, _ = screen.HandleMouse(testStyles(), 100, 24, MouseEvent{X: 1, Y: 8, Motion: true})
	screen = next.(FileExplorer)
	if screen.state.hoverAction != "" {
		t.Fatalf("chip hover did not clear: %q", screen.state.hoverAction)
	}
}

func TestExplorerMenuHoverMovesHighlight(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	screen := NewExplorer(ExplorerOptions{Root: root}).(FileExplorer)
	next, _ := screen.HandleMouse(testStyles(), 100, 30, MouseEvent{X: 5, Y: 4, Button: MouseButtonRight})
	screen = next.(FileExplorer)
	if screen.state.menu == nil {
		t.Fatal("right click did not open the menu")
	}
	rect := screen.state.menu.Bounds(testStyles(), 100, 30)
	// Row two below the title is the second item.
	next, _ = screen.HandleMouse(testStyles(), 100, 30, MouseEvent{
		X: rect.Left + 2, Y: rect.Top + 5, Motion: true,
	})
	screen = next.(FileExplorer)
	if screen.state.menu.Cursor != 1 {
		t.Fatalf("menu hover cursor = %d, want 1", screen.state.menu.Cursor)
	}
}

func TestExplorerNavHidesWhenMouseDisabled(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	off := NewExplorer(ExplorerOptions{Root: root, Mouse: false}).(FileExplorer)
	if plain := ansi.Strip(off.View(testStyles(), 100, 24)); strings.Contains(plain, "[back]") {
		t.Fatalf("nav chips rendered with mouse off:\n%s", plain)
	}
	on := NewExplorer(ExplorerOptions{Root: root, Mouse: true}).(FileExplorer)
	if plain := ansi.Strip(on.View(testStyles(), 100, 24)); !strings.Contains(plain, "[back]") {
		t.Fatalf("nav chips missing with mouse on:\n%s", plain)
	}
}

func TestExplorerNavUsesEqualWidthNerdIcons(t *testing.T) {
	actions := explorerNavActions(true)
	if len(actions) != len(explorerNavItems) {
		t.Fatalf("icon actions = %d, want %d", len(actions), len(explorerNavItems))
	}
	width := lipgloss.Width(actions[0].Label)
	if width != 5 {
		t.Fatalf("icon chip width = %d, want 5", width)
	}
	for _, action := range actions {
		if got := lipgloss.Width(action.Label); got != width {
			t.Fatalf("%s chip width = %d, want %d", action.ID, got, width)
		}
		if !strings.Contains(action.Label, icons.BackIcon) &&
			!strings.Contains(action.Label, icons.ForwardIcon) &&
			!strings.Contains(action.Label, icons.UpIcon) &&
			!strings.Contains(action.Label, icons.ReloadIcon) &&
			!strings.Contains(action.Label, icons.AnalyzeIcon) &&
			!strings.Contains(action.Label, icons.MenuIcon) {
			t.Fatalf("%s chip has no nerd glyph: %q", action.ID, action.Label)
		}
	}
	if plain := explorerNavActions(false); plain[0].Label != "[back]" {
		t.Fatalf("plain back chip = %q", plain[0].Label)
	}
}

func TestActionChipsHideWhenMouseDisabled(t *testing.T) {
	root := t.TempDir()
	off := NewStats(StatsOptions{Root: root, Mouse: false}).View(testStyles(), 100, 24)
	if strings.Contains(ansi.Strip(off), "[scan]") {
		t.Fatalf("stats chips rendered with mouse off:\n%s", ansi.Strip(off))
	}
	on := NewStats(StatsOptions{Root: root, Mouse: true}).View(testStyles(), 100, 24)
	if !strings.Contains(ansi.Strip(on), "[scan]") {
		t.Fatalf("stats chips missing with mouse on:\n%s", ansi.Strip(on))
	}
}

func TestAnalysisMenuMouseHoverAndClick(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "nested"), 0o755); err != nil {
		t.Fatalf("mkdir: %v", err)
	}
	screen := NewExplorer(ExplorerOptions{Root: root, Mouse: true}).(FileExplorer)
	next, _ := screen.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}})
	screen = next.(FileExplorer)
	if !screen.state.analysisMenu {
		t.Fatal("analyze menu did not open")
	}

	box := screen.renderAnalysisMenu(testStyles(), 100)
	bounds := overlay.Bounds(box, 100, 20)
	// Title, target line, and blank, then the duplicate-finder row.
	targetY := bounds.Top + 1 + 3 + 1

	next, _ = screen.HandleMouse(testStyles(), 100, 20, MouseEvent{
		X: bounds.Left + 2, Y: targetY, Motion: true,
	})
	screen = next.(FileExplorer)
	if screen.state.analysisCursor != 1 {
		t.Fatalf("hover cursor = %d, want 1", screen.state.analysisCursor)
	}

	next, command := screen.handleMouse(testStyles(), 100, 20, MouseEvent{
		X: bounds.Left + 2, Y: targetY, Button: MouseButtonLeft,
	})
	screen = next.(FileExplorer)
	if screen.state.analysisMenu {
		t.Fatal("click did not close the analyze menu")
	}
	if command == nil {
		t.Fatal("click returned no command")
	}
	request, ok := command().(AnalysisRequest)
	if !ok || request.Target != Duplicates {
		t.Fatalf("clicked target = %#v", request)
	}
}

func TestActionChipsUseNerdIcons(t *testing.T) {
	groups := map[string][]Action{
		"duplicates": duplicateActions(true),
		"temp":       tempActions(true),
		"stats":      statsActions(true),
		"overview":   overviewActions(true),
	}
	want := map[string]int{"duplicates": 5, "temp": 2, "stats": 4, "overview": 2}
	for name, actions := range groups {
		if len(actions) != want[name] {
			t.Fatalf("%s icon chips = %d, want %d", name, len(actions), want[name])
		}
		for _, action := range actions {
			if got := lipgloss.Width(action.Label); got != 5 {
				t.Fatalf("%s/%s chip width = %d, want 5", name, action.ID, got)
			}
			if !strings.HasPrefix(action.Label, "  ") || !strings.HasSuffix(action.Label, "  ") {
				t.Fatalf("%s/%s chip is not padded by two spaces: %q", name, action.ID, action.Label)
			}
			if strings.Contains(action.Label, "[") || strings.Contains(action.Label, "]") {
				t.Fatalf("%s/%s chip kept brackets: %q", name, action.ID, action.Label)
			}
		}
	}
}

func TestNerdIconChipsDrawAndClick(t *testing.T) {
	root := t.TempDir()
	plain := NewStats(StatsOptions{Root: root, NerdFonts: false, Mouse: true}).View(testStyles(), 100, 24)
	if !strings.Contains(ansi.Strip(plain), "[scan]") {
		t.Fatalf("plain stats chips missing:\n%s", ansi.Strip(plain))
	}
	iconView := ansi.Strip(NewStats(StatsOptions{Root: root, NerdFonts: true, Mouse: true}).View(testStyles(), 100, 24))
	if strings.Contains(iconView, "[scan]") {
		t.Fatalf("icon stats chips kept labels:\n%s", iconView)
	}
	if !strings.Contains(iconView, icons.ScanIcon) {
		t.Fatalf("icon stats chips missing the scan glyph:\n%s", iconView)
	}

	stats := NewStats(StatsOptions{Root: root, NerdFonts: true}).(StatsScreen)
	_, spans := renderActionBar(testStyles(), statsActions(true), 200, "")
	next, cmd := stats.HandleMouse(testStyles(), 80, 24, MouseEvent{X: spans[0].Start, Y: 3, Button: MouseButtonLeft})
	stats = next.(StatsScreen)
	if !stats.state.running || cmd == nil {
		t.Fatal("icon scan chip did not start a scan")
	}
	if stats.state.cancel != nil {
		stats.state.cancel()
	}
}

// viewTextPoint returns the first cell of label in the plain view.
func viewTextPoint(view, label string) (int, int, bool) {
	lines := strings.Split(ansi.Strip(view), "\n")
	for y, line := range lines {
		if x := strings.Index(line, label); x >= 0 {
			return x, y, true
		}
	}
	return 0, 0, false
}

func TestMinSizeDialogMouseButtons(t *testing.T) {
	screen := NewDuplicates(DuplicateOptions{Root: t.TempDir()})
	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	finder := screen.(DuplicateFinder)
	if finder.state.minDialog == nil {
		t.Fatal("m did not open the minimum-size dialog")
	}

	view := finder.View(testStyles(), 100, 20)
	x, y, ok := viewTextPoint(view, "[cancel]")
	if !ok {
		t.Fatalf("cancel button missing:\n%s", ansi.Strip(view))
	}
	next, _ := finder.HandleMouse(testStyles(), 100, 20, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if finder.state.minDialog != nil {
		t.Fatal("cancel button did not close the dialog")
	}

	screen, _ = finder.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}})
	finder = screen.(DuplicateFinder)
	view = finder.View(testStyles(), 100, 20)
	x, y, ok = viewTextPoint(view, "[apply]")
	if !ok {
		t.Fatalf("apply button missing:\n%s", ansi.Strip(view))
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 20, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if finder.state.minDialog != nil {
		t.Fatal("apply button did not close the dialog")
	}
}

func TestRulesEditorMouseRowsAndButtons(t *testing.T) {
	screen := NewDuplicates(DuplicateOptions{Root: t.TempDir()})
	screen, _ = screen.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'R'}})
	finder := screen.(DuplicateFinder)
	if finder.state.rules == nil {
		t.Fatal("R did not open the rule editor")
	}

	before := len(finder.state.rules.positions())
	view := finder.View(testStyles(), 100, 24)
	x, y, ok := viewTextPoint(view, "[add clause]")
	if !ok {
		t.Fatalf("add button missing:\n%s", ansi.Strip(view))
	}
	next, _ := finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if got := len(finder.state.rules.positions()); got != before+1 {
		t.Fatalf("add clause left %d rows, want %d", got, before+1)
	}

	// The clause rows sit directly under the action bar.
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: 2, Y: rulesHeaderRows + 1, Button: MouseButtonLeft,
	})
	finder = next.(DuplicateFinder)
	if finder.state.rules.cursor != 1 {
		t.Fatalf("row click cursor = %d, want 1", finder.state.rules.cursor)
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{
		X: 2, Y: rulesHeaderRows + 1, Button: MouseButtonLeft, Double: true,
	})
	finder = next.(DuplicateFinder)
	if finder.state.rules.edit == nil {
		t.Fatal("double click did not open the parameter editor")
	}

	view = finder.View(testStyles(), 100, 24)
	x, y, ok = viewTextPoint(view, "[add group]")
	if !ok {
		t.Fatalf("group button missing:\n%s", ansi.Strip(view))
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: x, Y: y, Motion: true})
	finder = next.(DuplicateFinder)
	if finder.state.rules.hoverAction != "group" {
		t.Fatalf("hover action = %q, want group", finder.state.rules.hoverAction)
	}

	view = finder.View(testStyles(), 100, 24)
	x, y, ok = viewTextPoint(view, "[cancel]")
	if !ok {
		t.Fatalf("cancel button missing:\n%s", ansi.Strip(view))
	}
	next, _ = finder.HandleMouse(testStyles(), 100, 24, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if finder.state.rules != nil {
		t.Fatal("cancel button did not close the rule editor")
	}
}

func TestDeleteDialogMouseCancel(t *testing.T) {
	root := t.TempDir()
	writeExplorerFile(t, filepath.Join(root, "a.txt"), "alpha")
	screen := NewExplorer(ExplorerOptions{Root: root, Mouse: true}).(FileExplorer)
	screen.state.dialog = &deleteDialog{
		mode:    trash.ModeTrash,
		targets: []deleteTarget{{Path: filepath.Join(root, "a.txt")}},
	}
	view := screen.View(testStyles(), 100, 24)
	x, y, ok := viewTextPoint(view, "[cancel]")
	if !ok {
		t.Fatalf("cancel button missing:\n%s", ansi.Strip(view))
	}
	next, _ := screen.HandleMouse(testStyles(), 100, 24, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	screen = next.(FileExplorer)
	if screen.state.dialog != nil {
		t.Fatal("cancel button did not close the delete dialog")
	}
}

func TestSettingsSaveButton(t *testing.T) {
	screen, saved := settingsScreen(t)
	view := screen.View(testStyles(), 100, 30)
	x, y, ok := viewTextPoint(view, "[save]")
	if !ok {
		t.Fatalf("save button missing:\n%s", ansi.Strip(view))
	}
	next, command := screen.HandleMouse(testStyles(), 100, 30, MouseEvent{X: x, Y: y, Button: MouseButtonLeft})
	if command == nil {
		t.Fatal("save button returned no command")
	}
	if len(*saved) != 1 {
		t.Fatalf("saved %d configurations, want 1", len(*saved))
	}
	if _, ok := next.(SettingsScreen); !ok {
		t.Fatalf("save returned %T", next)
	}
}
