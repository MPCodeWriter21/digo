package screens

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
)

func contextMenuFixture() *ContextMenu {
	return NewContextMenu("Actions · a.txt", 10, 10, []ContextMenuItem{
		{ID: "open", Label: "Open", Section: "Navigation", Shortcut: "enter"},
		{ID: "back", Label: "Back", Shortcut: "["},
		{ID: "rename", Label: "Rename", Section: "File", Shortcut: "R"},
		{ID: "delete", Label: "Delete", Section: "Danger", Shortcut: "d", Danger: true},
		{ID: "undo", Label: "Undo", Section: "Danger", Shortcut: "u", Disabled: true},
	})
}

func TestContextMenuRendersGroupsAndShortcuts(t *testing.T) {
	menu := contextMenuFixture()
	plain := ansi.Strip(menu.View(testStyles()))
	for _, want := range []string{"Actions · a.txt", "Navigation", "Open", "File", "Rename", "Danger", "Delete", "u"} {
		if !strings.Contains(plain, want) {
			t.Fatalf("menu is missing %q:\n%s", want, plain)
		}
	}
	if !strings.Contains(plain, "─") {
		t.Fatalf("menu has no section separator:\n%s", plain)
	}
	if menu.Cursor != 0 {
		t.Fatalf("initial cursor = %d, want 0", menu.Cursor)
	}
}

func TestContextMenuSkipsDisabledItems(t *testing.T) {
	menu := contextMenuFixture()
	menu.Move(-1)
	if menu.Cursor != 3 {
		t.Fatalf("wrap up landed on %d, want the disabled Undo skipped", menu.Cursor)
	}
	menu.Move(1)
	if menu.Cursor != 0 {
		t.Fatalf("wrap down landed on %d, want Open", menu.Cursor)
	}

	item, ok := menu.Selected()
	if !ok || item.ID != "open" {
		t.Fatalf("selected = %+v ok=%v", item, ok)
	}

	// Moving onto the trailing disabled item is refused.
	menu.Cursor = 3
	menu.Move(1)
	if menu.Cursor != 0 {
		t.Fatalf("cursor = %d, want 0 after skipping Undo", menu.Cursor)
	}
}

func TestContextMenuKeyRunsAndCloses(t *testing.T) {
	menu := contextMenuFixture()
	if id, closed, handled := menu.handleKey(tea.KeyMsg{Type: tea.KeyEnter}); id != "open" || !closed || !handled {
		t.Fatalf("enter = %q closed=%v handled=%v", id, closed, handled)
	}
	if id, closed, handled := menu.handleKey(tea.KeyMsg{Type: tea.KeyEsc}); id != "" || !closed || !handled {
		t.Fatalf("esc = %q closed=%v handled=%v", id, closed, handled)
	}
	if _, closed, handled := menu.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'x'}}); closed || !handled {
		t.Fatalf("unrelated key closed=%v handled=%v", closed, handled)
	}
}

func TestContextMenuPlacementStaysInsideTheScreen(t *testing.T) {
	menu := contextMenuFixture()
	rect := menu.Bounds(testStyles(), 40, 18)
	if rect.Left < 0 || rect.Top < 0 || rect.Right > 40 || rect.Bottom > 18 {
		t.Fatalf("rect = %+v falls outside 40x18", rect)
	}
	// A menu opened near the bottom-right edge flips before the clamp.
	menu.X, menu.Y = 38, 17
	rect = menu.Bounds(testStyles(), 40, 18)
	if rect.Right > 40 || rect.Bottom > 18 {
		t.Fatalf("edge rect = %+v falls outside 40x18", rect)
	}
}

func TestContextMenuClickAndHoverMapToItems(t *testing.T) {
	menu := contextMenuFixture()
	rect := menu.Bounds(testStyles(), 80, 30)
	rows := menu.rows(testStyles())
	renameRow := -1
	for index, row := range rows {
		if row.item >= 0 && menu.Items[row.item].ID == "rename" {
			renameRow = index
		}
	}
	if renameRow < 0 {
		t.Fatal("rename row is missing")
	}

	y := rect.Top + 1 + renameRow
	if _, closed := menu.handleMouse(testStyles(), 80, 30, MouseEvent{X: rect.Left + 2, Y: y, Motion: true}); closed {
		t.Fatal("hover closed the menu")
	}
	// Rename is the third item, so its index is 2.
	if menu.Cursor != 2 {
		t.Fatalf("hover cursor = %d, want 2", menu.Cursor)
	}

	id, closed := menu.handleMouse(testStyles(), 80, 30, MouseEvent{X: rect.Left + 2, Y: y, Button: MouseButtonLeft})
	if id != "rename" || !closed {
		t.Fatalf("click = %q closed=%v", id, closed)
	}
}

func TestDuplicateRightClickOpensMenu(t *testing.T) {
	finder := NewDuplicates(DuplicateOptions{Root: t.TempDir()}).(DuplicateFinder)
	if finder.state.menu != nil {
		t.Fatal("menu opened before a right click")
	}
	next, _ := finder.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 10, Y: 8, Button: MouseButtonRight})
	finder = next.(DuplicateFinder)
	if finder.state.menu == nil {
		t.Fatal("right click did not open the duplicates menu")
	}
	if item := finder.state.menu.Items[0]; item.Label != "Scan" {
		t.Fatalf("first menu item = %+v", item)
	}

	next, _ = finder.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 1, Y: 1, Button: MouseButtonLeft})
	finder = next.(DuplicateFinder)
	if finder.state.menu != nil {
		t.Fatal("a click outside did not close the duplicates menu")
	}
}

func TestTempAndStatsRightClickOpenMenus(t *testing.T) {
	temp := NewTemp(TempOptions{Root: t.TempDir()}).(TempFinder)
	next, _ := temp.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 10, Y: 8, Button: MouseButtonRight})
	temp = next.(TempFinder)
	if temp.state.menu == nil {
		t.Fatal("right click did not open the temp menu")
	}
	next, _ = temp.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	temp = next.(TempFinder)
	if temp.state.menu != nil {
		t.Fatal("escape did not close the temp menu")
	}

	stats := NewStats(StatsOptions{Root: t.TempDir()}).(StatsScreen)
	next, _ = stats.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 10, Y: 8, Button: MouseButtonRight})
	stats = next.(StatsScreen)
	if stats.state.menu == nil {
		t.Fatal("right click did not open the stats menu")
	}
	if got := stats.state.menu.Items[0].Shortcut; got == "" {
		t.Fatal("scan item has no shortcut hint")
	}
}

func TestOverviewRightClickOpensMenu(t *testing.T) {
	overview := NewOverview(OverviewOptions{Root: t.TempDir()}).(OverviewScreen)
	next, _ := overview.HandleMouse(testStyles(), 80, 24, MouseEvent{X: 10, Y: 8, Button: MouseButtonRight})
	overview = next.(OverviewScreen)
	if overview.state.menu == nil {
		t.Fatal("right click did not open the overview menu")
	}
	if overview.state.menu.Items[3].Label != "Open section" || !overview.state.menu.Items[3].Disabled {
		t.Fatalf("activate item = %+v, want it disabled before a scan", overview.state.menu.Items[3])
	}
	next, _ = overview.handleKey(tea.KeyMsg{Type: tea.KeyEsc})
	overview = next.(OverviewScreen)
	if overview.state.menu != nil {
		t.Fatal("escape did not close the overview menu")
	}
}
