package screens

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// statsContextMenu builds the right-click menu for the statistics table.
func (s StatsScreen) statsContextMenu(x, y int) *ContextMenu {
	state := s.state
	keys := state.options.Keys
	title := "Statistics"
	if len(state.result.Types) > 0 {
		title = "Statistics · types"
	}

	items := []ContextMenuItem{
		{ID: "scan", Label: "Scan", Section: "Scan", Shortcut: menuKey(keys, "stats", "scan"), Disabled: state.running},
		{ID: "cancel", Label: "Cancel scan", Shortcut: menuKey(keys, "stats", "cancel"), Disabled: !state.running},
		{ID: "tree", Label: "Toggle tree scan", Section: "View", Shortcut: menuKey(keys, "stats", "toggle_tree"), Disabled: state.running},
		{ID: "order", Label: "Sort by count/size", Shortcut: menuKey(keys, "stats", "sort_by"), Disabled: len(state.result.Types) == 0},
	}
	return NewContextMenu(title, x, y, items)
}

// handleMenuKey drives the context menu.
func (s StatsScreen) handleMenuKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	menu := s.state.menu
	if menu == nil {
		return s, nil
	}
	id, closed, _ := menu.handleKey(key)
	if id != "" {
		return s.runMenuAction(id)
	}
	if closed {
		s.state.menu = nil
	}
	return s, nil
}

// runMenuAction closes the menu and runs one command.
func (s StatsScreen) runMenuAction(id string) (Screen, tea.Cmd) {
	s.state.menu = nil
	switch id {
	case "scan":
		if s.state.running {
			s.state.status = "A scan is already running. Press c to cancel it."
			return s, nil
		}
		return s, s.startScan()
	case "cancel":
		if !s.state.running || s.state.cancel == nil {
			s.state.status = "No scan is running."
			return s, nil
		}
		s.state.cancel()
		s.state.status = "Cancelling the scan..."
	case "tree":
		s.state.options.Tree = !s.state.options.Tree
		return s, s.startScan()
	case "order":
		s.state.byCount = !s.state.byCount
		if s.state.byCount {
			s.state.status = "Sorted by file count."
		} else {
			s.state.status = "Sorted by total size."
		}
		s.state.sortTypes()
		s.state.cursor = 0
		s.state.offset = 0
	}
	return s, nil
}

// handleMenuMouse drives hover, clicks, and the wheel over the open menu.
func (s StatsScreen) handleMenuMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	menu := s.state.menu
	if menu == nil {
		return s, nil
	}
	id, closed := menu.handleMouse(styles, width, height, event)
	if id != "" {
		return s.runMenuAction(id)
	}
	if closed {
		s.state.menu = nil
	}
	return s, nil
}

// openMenuAt opens the menu at a content-relative cell.
func (s StatsScreen) openMenuAt(x, y int) (Screen, tea.Cmd) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	s.state.menu = s.statsContextMenu(x, y)
	return s, nil
}
