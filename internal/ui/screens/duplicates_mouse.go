package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// HandleMouse implements MouseHandler for the duplicate finder.
func (d DuplicateFinder) HandleMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := d.state
	if event.Motion {
		if state.menu != nil {
			state.menu.hover(styles, width, height, event)
			return d, nil
		}
		if state.rules != nil {
			next, _ := d.handleRulesMouse(styles, width, height, event)
			return next, nil
		}
		if state.minDialog != nil {
			next, _ := d.handleMinSizeMouse(styles, width, height, event)
			return next, nil
		}
		return d.handleHover(styles, width, height, event), nil
	}
	if state.menu != nil {
		return d.handleMenuMouse(styles, width, height, event)
	}
	if state.rules != nil {
		return d.handleRulesMouse(styles, width, height, event)
	}
	if state.minDialog != nil {
		return d.handleMinSizeMouse(styles, width, height, event)
	}
	if state.dialog != nil {
		box := state.dialog.view(styles, width, height)
		if id, ok := actionBarHitBox(styles, state.dialog.actions(), box, width, height, event); ok {
			switch id {
			case "confirm":
				return d.handleDialogKey(tea.KeyMsg{Type: tea.KeyEnter})
			case "permanent":
				state.dialog.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
			case "cancel":
				state.dialog = nil
				state.status = "Deletion cancelled."
			}
			return d, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.dialog = nil
			state.status = "Deletion cancelled."
		}
		return d, nil
	}
	if state.rename != nil {
		box := state.rename.view(styles, width, height)
		if popupWheel(&state.rename.scroll, box, width, height, event) {
			return d, nil
		}
		if id, ok := actionBarHitBox(styles, renameDialogActions, box, width, height, event); ok {
			switch id {
			case "apply":
				switch state.rename.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}) {
				case renameActionApplied:
					return d.finishRename()
				}
			case "cancel":
				state.rename = nil
				state.status = "Batch rename cancelled."
			}
			return d, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.rename = nil
			state.status = "Batch rename cancelled."
		}
		return d, nil
	}
	if state.moveBox != nil {
		box := state.moveBox.view(styles, width, height)
		if popupWheel(&state.moveBox.scroll, box, width, height, event) {
			return d, nil
		}
		if id, ok := actionBarHitBox(styles, moveDialogActions, box, width, height, event); ok {
			switch id {
			case "move":
				switch state.moveBox.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}}) {
				case renameActionApplied:
					return d.finishMove()
				}
			case "cancel":
				state.moveBox = nil
				state.status = "Batch move cancelled."
			}
			return d, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.moveBox = nil
			state.status = "Batch move cancelled."
		}
		return d, nil
	}
	if state.info != nil {
		if event.Wheel != 0 || event.Button != MouseButtonLeft {
			return d, nil
		}
		box := state.info.view(styles, width, height)
		if mouseOutside(box, width, height, event) {
			state.info = nil
			return d, nil
		}
		line, ok := mousePopupLine(box, width, height, event)
		if !ok {
			return d, nil
		}
		switch {
		case strings.Contains(line, "compute SHA-256"):
			command, started := state.info.startHash()
			if !started {
				return d, nil
			}
			return d, command
		case strings.Contains(line, "esc/i close"):
			state.info = nil
		}
		return d, nil
	}

	if id, ok := actionBarHit(styles, duplicateActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); ok {
		return d.runAction(id)
	}

	if event.Wheel == 0 && event.Button == MouseButtonRight {
		visible := height - 5
		if visible < 1 {
			visible = 1
		}
		if index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.rows), visible); ok {
			state.cursor = index
			state.normalizeCursor()
		}
		return d.openMenuAt(event.X, event.Y)
	}
	if event.Wheel != 0 {
		state.cursor = clampMouseIndex(state.cursor+event.Wheel*mouseWheelStep(height), len(state.rows))
		state.normalizeCursor()
		return d, nil
	}
	if event.Button != MouseButtonLeft {
		return d, nil
	}
	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.rows), visible)
	if !ok {
		return d, nil
	}
	state.cursor = index
	state.normalizeCursor()
	if !event.Double {
		return d, nil
	}
	row := state.rows[state.cursor]
	if row.dirGroup >= 0 {
		state.toggleSelection()
		return d, nil
	}
	if row.section != "" || row.file < 0 {
		return d, nil
	}
	return d.openInfo()
}

// handleHover updates the pointer highlight without moving the cursor.
func (d DuplicateFinder) handleHover(styles theme.Styles, width, height int, event MouseEvent) Screen {
	state := d.state
	if state.rules != nil || state.minDialog != nil || state.dialog != nil ||
		state.rename != nil || state.moveBox != nil || state.info != nil {
		return d
	}
	if id := actionBarHover(styles, duplicateActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); id != "" {
		state.hoverAction = id
		state.hoverRow = -1
		return d
	}
	state.hoverAction = ""
	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	state.hoverRow = hoverListIndex(event.Y, 4, state.offset, len(state.rows), visible)
	return d
}

// handleMinSizeMouse applies the minimum-size editor buttons. Typing stays on
// the keyboard because the dialog edits text.
func (d DuplicateFinder) handleMinSizeMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := d.state
	dialog := state.minDialog
	if dialog == nil {
		return d, nil
	}
	box := d.renderMinSizeDialog(styles, width, height)
	if event.Motion {
		dialog.hoverAction = actionBarHoverView(styles, minSizeActions, box, event)
		return d, nil
	}
	id, ok := actionBarHitView(styles, minSizeActions, box, event)
	if !ok {
		return d, nil
	}
	dialog.hoverAction = ""
	switch id {
	case "apply":
		return d.applyMinSize()
	case "cancel":
		state.minDialog = nil
		state.status = "Minimum size unchanged."
	}
	return d, nil
}
