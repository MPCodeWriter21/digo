package screens

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// tempContextMenu builds the right-click menu for the focused temp item or the
// selected items.
func (t TempFinder) tempContextMenu(x, y int) *ContextMenu {
	state := t.state
	keys := state.options.Keys

	hasFocus := len(state.focusedPaths()) > 0
	selected := len(state.selected)
	title := "Temp files"
	switch {
	case selected > 1:
		title = fmt.Sprintf("Temp files · %d selected", selected)
	case selected == 1:
		title = "Temp files · 1 selected"
	case hasFocus:
		title = "Temp files · focused"
	}

	undoable := state.lastRename != nil || state.lastMove != nil
	items := []ContextMenuItem{
		{ID: "scan", Label: "Scan", Section: "Scan", Shortcut: menuKey(keys, "temp", "scan"), Disabled: state.running},
		{ID: "cancel", Label: "Cancel scan", Shortcut: menuKey(keys, "temp", "cancel"), Disabled: !state.running},
		{ID: "select", Label: "Toggle selection", Section: "Selection", Shortcut: menuKey(keys, "temp", "select"), Disabled: len(state.rows) == 0},
		{ID: "select_all", Label: "Select all", Shortcut: menuKey(keys, "temp", "select_all"), Disabled: len(state.rows) == 0},
		{ID: "clear", Label: "Clear selection", Shortcut: menuKey(keys, "temp", "clear"), Disabled: selected == 0},
		{ID: "copy_path", Label: "Copy path", Section: "File", Shortcut: menuKey(keys, "temp", "copy_path"), Disabled: !hasFocus},
		{ID: "copy_selected", Label: "Copy selected paths", Shortcut: menuKey(keys, "temp", "copy_selected"), Disabled: selected == 0},
		{ID: "reveal", Label: "Reveal", Shortcut: menuKey(keys, "temp", "reveal"), Disabled: !hasFocus},
		{ID: "reveal_in_explorer", Label: "Show in Explorer", Shortcut: menuKey(keys, "temp", "reveal_in_explorer"), Disabled: !hasFocus},
		{ID: "info", Label: "File info", Shortcut: menuKey(keys, "temp", "info"), Disabled: !hasFocus},
		{ID: "rename", Label: "Batch rename", Section: "Actions", Shortcut: menuKey(keys, "temp", "rename"), Disabled: !hasFocus && selected == 0},
		{ID: "move", Label: "Batch move", Shortcut: menuKey(keys, "temp", "move"), Disabled: !hasFocus && selected == 0},
		{ID: "undo", Label: "Undo last batch", Shortcut: menuKey(keys, "temp", "undo"), Disabled: !undoable},
		{ID: "redo", Label: "Redo last batch", Shortcut: menuKey(keys, "temp", "redo"), Disabled: !state.redo.available()},
		{ID: "delete", Label: "Delete", Section: "Danger", Shortcut: menuKey(keys, "temp", "delete"), Danger: true, Disabled: !hasFocus && selected == 0},
	}
	return NewContextMenu(title, x, y, items)
}

// handleMenuKey drives the context menu.
func (t TempFinder) handleMenuKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	menu := t.state.menu
	if menu == nil {
		return t, nil
	}
	id, closed, _ := menu.handleKey(key)
	if id != "" {
		return t.runMenuAction(id)
	}
	if closed {
		t.state.menu = nil
	}
	return t, nil
}

// runMenuAction closes the menu and runs one command.
func (t TempFinder) runMenuAction(id string) (Screen, tea.Cmd) {
	t.state.menu = nil
	switch id {
	case "scan":
		if t.state.running {
			t.state.status = "A scan is already running. Press c to cancel it."
			return t, nil
		}
		return t, t.startScan()
	case "cancel":
		if !t.state.running || t.state.cancel == nil {
			t.state.status = "No scan is running."
			return t, nil
		}
		t.state.cancel()
		t.state.status = "Cancelling the scan..."
	case "select":
		t.state.toggleSelection()
	case "select_all":
		t.state.selectAll()
	case "clear":
		t.state.clearSelection()
	case "copy_path":
		return t.copyFocused()
	case "copy_selected":
		return t.copySelected()
	case "reveal":
		return t.revealFocused()
	case "reveal_in_explorer":
		return t.showInExplorer()
	case "info":
		return t.openInfo()
	case "rename":
		return t.openRenameDialog()
	case "move":
		return t.openMoveDialog()
	case "undo":
		return t.undoRename()
	case "redo":
		return t.redoRename()
	case "delete":
		return t.openDeleteDialog()
	}
	return t, nil
}

// handleMenuMouse drives hover, clicks, and the wheel over the open menu.
func (t TempFinder) handleMenuMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	menu := t.state.menu
	if menu == nil {
		return t, nil
	}
	id, closed := menu.handleMouse(styles, width, height, event)
	if id != "" {
		return t.runMenuAction(id)
	}
	if closed {
		t.state.menu = nil
	}
	return t, nil
}

// openMenuAt opens the menu at a content-relative cell.
func (t TempFinder) openMenuAt(x, y int) (Screen, tea.Cmd) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	t.state.menu = t.tempContextMenu(x, y)
	return t, nil
}
