package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// HandleMouse implements MouseHandler for the temp-file finder.
func (t TempFinder) HandleMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := t.state
	if event.Motion {
		if state.menu != nil {
			state.menu.hover(styles, width, height, event)
			return t, nil
		}
		return t.handleHover(styles, width, height, event), nil
	}
	if state.menu != nil {
		return t.handleMenuMouse(styles, width, height, event)
	}
	if state.dialog != nil {
		box := state.dialog.view(styles, width, height)
		if id, ok := actionBarHitBox(styles, state.dialog.actions(), box, width, height, event); ok {
			switch id {
			case "confirm":
				if state.dialog.handleKey(tea.KeyMsg{Type: tea.KeyEnter}) == deleteActionConfirm {
					return t.confirmDelete()
				}
			case "permanent":
				state.dialog.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
			case "cancel":
				state.dialog = nil
				state.status = "Deletion cancelled."
			}
			return t, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.dialog = nil
			state.status = "Deletion cancelled."
		}
		return t, nil
	}
	if state.rename != nil {
		box := state.rename.view(styles, width, height)
		if popupWheel(&state.rename.scroll, box, width, height, event) {
			return t, nil
		}
		if id, ok := actionBarHitBox(styles, renameDialogActions, box, width, height, event); ok {
			switch id {
			case "apply":
				if state.rename.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}) == renameActionApplied {
					return t.finishRename()
				}
			case "cancel":
				state.rename = nil
				state.status = "Batch rename cancelled."
			}
			return t, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.rename = nil
			state.status = "Batch rename cancelled."
		}
		return t, nil
	}
	if state.moveBox != nil {
		box := state.moveBox.view(styles, width, height)
		if popupWheel(&state.moveBox.scroll, box, width, height, event) {
			return t, nil
		}
		if id, ok := actionBarHitBox(styles, moveDialogActions, box, width, height, event); ok {
			switch id {
			case "move":
				if state.moveBox.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}}) == renameActionApplied {
					return t.finishMove()
				}
			case "cancel":
				state.moveBox = nil
				state.status = "Batch move cancelled."
			}
			return t, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.moveBox = nil
			state.status = "Batch move cancelled."
		}
		return t, nil
	}
	if state.info != nil {
		if event.Wheel != 0 || event.Button != MouseButtonLeft {
			return t, nil
		}
		box := state.info.view(styles, width, height)
		if mouseOutside(box, width, height, event) {
			state.info = nil
			return t, nil
		}
		line, ok := mousePopupLine(box, width, height, event)
		if !ok {
			return t, nil
		}
		switch {
		case strings.Contains(line, "compute SHA-256"):
			command, started := state.info.startHash()
			if !started {
				return t, nil
			}
			return t, command
		case strings.Contains(line, "esc/i close"):
			state.info = nil
		}
		return t, nil
	}

	if id, ok := actionBarHit(styles, tempActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); ok {
		return t.runAction(id)
	}

	if event.Wheel == 0 && event.Button == MouseButtonRight {
		visible := height - 5
		if visible < 1 {
			visible = 1
		}
		if index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.rows), visible); ok {
			state.cursor = index
		}
		return t.openMenuAt(event.X, event.Y)
	}
	if event.Wheel != 0 {
		state.cursor = clampMouseIndex(state.cursor+event.Wheel*mouseWheelStep(height), len(state.rows))
		return t, nil
	}
	if event.Button != MouseButtonLeft {
		return t, nil
	}
	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.rows), visible)
	if !ok {
		return t, nil
	}
	state.cursor = index
	if !event.Double {
		return t, nil
	}
	if state.rows[state.cursor].item < 0 {
		state.toggleSelection()
		return t, nil
	}
	return t.openInfo()
}

// handleHover updates the pointer highlight without moving the cursor.
func (t TempFinder) handleHover(styles theme.Styles, width, height int, event MouseEvent) Screen {
	state := t.state
	if state.dialog != nil || state.rename != nil || state.moveBox != nil || state.info != nil {
		return t
	}
	if id := actionBarHover(styles, tempActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); id != "" {
		state.hoverAction = id
		state.hoverRow = -1
		return t
	}
	state.hoverAction = ""
	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	state.hoverRow = hoverListIndex(event.Y, 4, state.offset, len(state.rows), visible)
	return t
}
