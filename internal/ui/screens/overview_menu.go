package screens

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// overviewContextMenu builds the right-click menu for the overview report.
func (s OverviewScreen) overviewContextMenu(x, y int) *ContextMenu {
	state := s.state
	keys := state.options.Keys
	title := "Overview"
	if state.hasData {
		title = "Overview · report"
	}

	items := []ContextMenuItem{
		{ID: "scan", Label: "Run analysis", Section: "Report", Shortcut: menuKey(keys, "overview", "scan"), Disabled: state.running},
		{ID: "refresh", Label: "Rerun analysis", Shortcut: menuKey(keys, "overview", "refresh"), Disabled: state.running},
		{ID: "cancel", Label: "Cancel scan", Shortcut: menuKey(keys, "overview", "cancel"), Disabled: !state.running},
		{ID: "activate", Label: "Open section", Section: "Navigate", Shortcut: menuKey(keys, "overview", "activate"), Disabled: !state.hasData},
		{ID: "reveal_in_explorer", Label: "Show in Explorer", Shortcut: menuKey(keys, "overview", "reveal_in_explorer"), Disabled: !state.hasData},
	}
	return NewContextMenu(title, x, y, items)
}

// handleMenuKey drives the context menu.
func (s OverviewScreen) handleMenuKey(key tea.KeyMsg) (Screen, tea.Cmd) {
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
func (s OverviewScreen) runMenuAction(id string) (Screen, tea.Cmd) {
	s.state.menu = nil
	switch id {
	case "scan", "refresh":
		if s.state.running {
			s.state.status = "An analysis is already running. Press c to cancel it."
			return s, nil
		}
		return s, s.startScan()
	case "cancel":
		if !s.state.running || s.state.cancel == nil {
			s.state.status = "No analysis is running."
			return s, nil
		}
		s.state.cancel()
		s.state.status = "Cancelling the analysis..."
	case "activate":
		return s, s.activate()
	case "reveal_in_explorer":
		return s, s.showInExplorer()
	}
	return s, nil
}

// handleMenuMouse drives hover, clicks, and the wheel over the open menu.
func (s OverviewScreen) handleMenuMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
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
func (s OverviewScreen) openMenuAt(x, y int) (Screen, tea.Cmd) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	s.state.menu = s.overviewContextMenu(x, y)
	return s, nil
}
