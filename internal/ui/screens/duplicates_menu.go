package screens

import (
	"fmt"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// duplicateContextMenu builds the right-click menu for the focused duplicate
// row or the selected copies.
func (d DuplicateFinder) duplicateContextMenu(x, y int) *ContextMenu {
	state := d.state
	keys := state.options.Keys

	path, hasFocus := state.focusedPath()
	title := "Actions"
	if len(state.selected) > 0 {
		title = fmt.Sprintf("Actions · %d selected", len(state.selected))
	} else if hasFocus {
		title = "Actions · " + filepath.Base(path)
	}
	undoable := state.lastRename != nil || state.lastMove != nil

	items := []ContextMenuItem{
		{ID: "scan", Label: "Scan", Section: "Scan", Shortcut: menuKey(keys, "duplicates", "scan"), Disabled: state.running},
		{ID: "cancel", Label: "Cancel scan", Shortcut: menuKey(keys, "duplicates", "cancel"), Disabled: !state.running},
		{ID: "scope", Label: "Cycle scope", Shortcut: menuKey(keys, "duplicates", "scope"), Disabled: state.running},
		{ID: "min", Label: "Minimum size", Shortcut: menuKey(keys, "duplicates", "min_size"), Disabled: state.running},
		{ID: "rules", Label: "Duplicate rules", Shortcut: menuKey(keys, "duplicates", "rules"), Disabled: state.running},
		{ID: "select_one_copy", Label: "Select one copy", Section: "Selection", Shortcut: menuKey(keys, "duplicates", "select_one_copy"), Disabled: len(state.rows) == 0},
		{ID: "select_all_but_newest", Label: "Select all but newest", Shortcut: menuKey(keys, "duplicates", "select_all_but_newest"), Disabled: len(state.rows) == 0},
		{ID: "select_all", Label: "Select all", Shortcut: menuKey(keys, "duplicates", "select_all"), Disabled: len(state.rows) == 0},
		{ID: "clear", Label: "Clear selection", Shortcut: menuKey(keys, "duplicates", "clear"), Disabled: len(state.selected) == 0},
		{ID: "copy_path", Label: "Copy path", Section: "File", Shortcut: menuKey(keys, "duplicates", "copy_path"), Disabled: !hasFocus && len(state.selected) == 0},
		{ID: "copy_selected", Label: "Copy selected paths", Shortcut: menuKey(keys, "duplicates", "copy_selected"), Disabled: len(state.selected) == 0},
		{ID: "reveal", Label: "Reveal", Shortcut: menuKey(keys, "duplicates", "reveal"), Disabled: !hasFocus},
		{ID: "reveal_in_explorer", Label: "Show in Explorer", Shortcut: menuKey(keys, "duplicates", "reveal_in_explorer"), Disabled: !hasFocus},
		{ID: "info", Label: "File info", Shortcut: menuKey(keys, "duplicates", "info"), Disabled: !hasFocus},
		{ID: "rename", Label: "Batch rename", Section: "Actions", Shortcut: menuKey(keys, "duplicates", "rename"), Disabled: !hasFocus && len(state.selected) == 0},
		{ID: "move", Label: "Batch move", Shortcut: menuKey(keys, "duplicates", "move"), Disabled: !hasFocus && len(state.selected) == 0},
		{ID: "undo", Label: "Undo last batch", Shortcut: menuKey(keys, "duplicates", "undo"), Disabled: !undoable},
		{ID: "redo", Label: "Redo last batch", Shortcut: menuKey(keys, "duplicates", "redo"), Disabled: !state.redo.available()},
		{ID: "delete", Label: "Delete", Section: "Danger", Shortcut: menuKey(keys, "duplicates", "delete"), Danger: true, Disabled: !hasFocus && len(state.selected) == 0},
	}
	return NewContextMenu(title, x, y, items)
}

// runMenuAction closes the menu and runs one command.
func (d DuplicateFinder) runMenuAction(id string) (Screen, tea.Cmd) {
	d.state.menu = nil
	switch id {
	case "scan":
		if d.state.running {
			return d, nil
		}
		return d, d.startScan()
	case "cancel":
		if !d.state.running || d.state.cancel == nil {
			return d, nil
		}
		d.state.cancel()
		d.state.status = "Cancelling the scan..."
	case "scope":
		return d.toggleScope()
	case "min":
		return d.openMinSizeDialog()
	case "rules":
		d.state.rules = newRuleEditor(d.state.options)
	case "select_one_copy":
		count, bytes := d.state.selectOneCopy()
		d.state.status = fmt.Sprintf("Selected %d directory cop%s (%s) to delete; one copy of every group stays.",
			count, plural(count, "y", "ies"), humanBytes(bytes))
	case "select_all_but_newest":
		count, bytes := d.state.selectAllButNewest()
		d.state.status = fmt.Sprintf("Selected %d directory cop%s (%s); the newest copy of every group stays.",
			count, plural(count, "y", "ies"), humanBytes(bytes))
	case "select_all":
		d.state.selectAll()
	case "clear":
		d.state.clearSelection()
	case "copy_path":
		return d.copyFocused()
	case "copy_selected":
		return d.copySelected()
	case "reveal":
		return d.revealFocused()
	case "reveal_in_explorer":
		return d.showInExplorer()
	case "info":
		return d.openInfo()
	case "rename":
		return d.openRenameDialog()
	case "move":
		return d.openMoveDialog()
	case "undo":
		return d.undoRename()
	case "redo":
		return d.redoRename()
	case "delete":
		return d.openDeleteDialog()
	}
	return d, nil
}

// handleMenuKey drives the context menu.
func (d DuplicateFinder) handleMenuKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	menu := d.state.menu
	if menu == nil {
		return d, nil
	}
	id, closed, _ := menu.handleKey(key)
	if id != "" {
		return d.runMenuAction(id)
	}
	if closed {
		d.state.menu = nil
	}
	return d, nil
}

// handleMenuMouse drives hover, clicks, and the wheel over the open menu.
func (d DuplicateFinder) handleMenuMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	menu := d.state.menu
	if menu == nil {
		return d, nil
	}
	id, closed := menu.handleMouse(styles, width, height, event)
	if id != "" {
		return d.runMenuAction(id)
	}
	if closed {
		d.state.menu = nil
	}
	return d, nil
}

// openMenuAt opens the menu at a content-relative cell.
func (d DuplicateFinder) openMenuAt(x, y int) (Screen, tea.Cmd) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	d.state.menu = d.duplicateContextMenu(x, y)
	return d, nil
}
