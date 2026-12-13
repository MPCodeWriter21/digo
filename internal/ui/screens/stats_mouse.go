package screens

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// HandleMouse implements MouseHandler for the statistics table.
func (s StatsScreen) HandleMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := s.state
	if event.Motion {
		if state.menu != nil {
			state.menu.hover(styles, width, height, event)
			return s, nil
		}
		return s.handleHover(styles, width, height, event), nil
	}
	if state.menu != nil {
		return s.handleMenuMouse(styles, width, height, event)
	}
	if id, ok := actionBarHit(styles, statsActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); ok {
		return s.runAction(id)
	}
	if event.Wheel == 0 && event.Button == MouseButtonRight {
		visible := height - 7
		if visible < 1 {
			visible = 1
		}
		if index, ok := mouseListIndex(event.Y, 5, state.offset, len(state.result.Types), visible); ok {
			state.cursor = index
		}
		return s.openMenuAt(event.X, event.Y)
	}
	if event.Wheel != 0 {
		state.cursor = clampMouseIndex(state.cursor+event.Wheel*mouseWheelStep(height), len(state.result.Types))
		return s, nil
	}
	if event.Button != MouseButtonLeft {
		return s, nil
	}
	visible := height - 7
	if visible < 1 {
		visible = 1
	}
	index, ok := mouseListIndex(event.Y, 5, state.offset, len(state.result.Types), visible)
	if !ok {
		return s, nil
	}
	state.cursor = index
	return s, nil
}

// handleHover updates the pointer highlight without moving the cursor.
func (s StatsScreen) handleHover(styles theme.Styles, width, height int, event MouseEvent) Screen {
	state := s.state
	if id := actionBarHover(styles, statsActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); id != "" {
		state.hoverAction = id
		state.hoverRow = -1
		return s
	}
	state.hoverAction = ""
	visible := height - 7
	if visible < 1 {
		visible = 1
	}
	state.hoverRow = hoverListIndex(event.Y, 5, state.offset, len(state.result.Types), visible)
	return s
}
