package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/overlay"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// HandleMouse implements MouseHandler for the file explorer. The router sends
// mouse events here instead of through Update, so the preview refresh that
// Update performs is repeated after the handler moves the cursor.
func (e FileExplorer) HandleMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	if event.Motion {
		return e.handleHover(styles, width, height, event), nil
	}
	next, command := e.handleMouse(styles, width, height, event)
	explorer, ok := next.(FileExplorer)
	if !ok {
		return next, command
	}
	return explorer, tea.Batch(command, explorer.syncPreview())
}

// handleMouse applies one mouse event and returns the updated screen.
func (e FileExplorer) handleMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := e.state
	if state.deleting {
		return e, nil
	}
	fullWidth, fullHeight := width, height
	if next, command, handled := e.handleTerminalMouse(styles, fullWidth, fullHeight, event); handled {
		return next, command
	}
	panelWidth, panelHeight, split := e.terminalSplit(fullWidth, fullHeight)
	if split {
		if state.term.mode == terminalRight {
			width = fullWidth - panelWidth
		} else {
			height = fullHeight - panelHeight
		}
	}
	if !split {
		if previewWidth, ok := e.previewPanelSplit(fullWidth, fullHeight); ok {
			if !state.modalOpen() {
				if event.X >= fullWidth-previewWidth {
					return e.handlePreviewMouse(event)
				}
				if event.Button == MouseButtonLeft && state.preview.focused {
					state.preview.focused = false
				}
			}
			width = fullWidth - previewWidth
		}
	}
	if state.menu != nil {
		return e.handleMenuMouse(styles, width, height, event)
	}
	if state.dialog != nil {
		box := state.dialog.view(styles, width, height)
		if id, ok := actionBarHitBox(styles, state.dialog.actions(), box, width, height, event); ok {
			switch id {
			case "confirm":
				if state.dialog.handleKey(tea.KeyMsg{Type: tea.KeyEnter}) == deleteActionConfirm {
					return e.confirmDelete()
				}
			case "permanent":
				state.dialog.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'p'}})
			case "cancel":
				state.dialog = nil
				state.status = "Deletion cancelled."
			}
			return e, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.dialog = nil
			state.status = "Deletion cancelled."
		}
		return e, nil
	}
	if state.rename != nil {
		box := state.rename.view(styles, width, height)
		if popupWheel(&state.rename.scroll, box, width, height, event) {
			return e, nil
		}
		if id, ok := actionBarHitBox(styles, renameDialogActions, box, width, height, event); ok {
			switch id {
			case "apply":
				if state.rename.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'a'}}) == renameActionApplied {
					return e.finishRename()
				}
			case "cancel":
				state.rename = nil
				state.status = "Batch rename cancelled."
			}
			return e, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.rename = nil
			state.status = "Batch rename cancelled."
		}
		return e, nil
	}
	if state.moveBox != nil {
		box := state.moveBox.view(styles, width, height)
		if popupWheel(&state.moveBox.scroll, box, width, height, event) {
			return e, nil
		}
		if id, ok := actionBarHitBox(styles, moveDialogActions, box, width, height, event); ok {
			switch id {
			case "move":
				if state.moveBox.handleKey(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'m'}}) == renameActionApplied {
					return e.finishMove()
				}
			case "cancel":
				state.moveBox = nil
				state.status = "Batch move cancelled."
			}
			return e, nil
		}
		if event.Wheel == 0 && event.Button == MouseButtonLeft &&
			mouseOutside(box, width, height, event) {
			state.moveBox = nil
			state.status = "Batch move cancelled."
		}
		return e, nil
	}
	if state.pasteBox != nil {
		return e.handlePasteMouse(styles, width, height, event)
	}
	if state.search.prompt != promptNone {
		return e.handlePromptMouse(styles, width, height, event)
	}
	if state.analysisMenu {
		if event.Wheel != 0 {
			return e, nil
		}
		if event.Button == MouseButtonRight {
			state.analysisMenu = false
			state.status = "Analysis menu closed."
			return e, nil
		}
		if event.Button != MouseButtonLeft {
			return e, nil
		}
		if mouseOutside(e.renderAnalysisMenu(styles, width), width, height, event) {
			state.analysisMenu = false
			state.status = "Analysis menu closed."
			return e, nil
		}
		if index, ok := e.analysisMenuTargetAt(styles, width, height, event); ok {
			state.analysisCursor = index
			return e.runAnalysisTarget(index)
		}
		return e, nil
	}
	if state.info != nil {
		return e.handleInfoMouse(styles, width, height, event)
	}

	if event.Wheel == 0 && event.Button == MouseButtonBackward {
		return e.navigateHistory(-1)
	}
	if event.Wheel == 0 && event.Button == MouseButtonForward {
		return e.navigateHistory(1)
	}
	if action, ok := explorerNavHit(styles, width, e.state.options.NerdFonts, event); ok {
		return e.runNavAction(action)
	}
	if event.Wheel == 0 && event.Button == MouseButtonRight {
		if state.search.active || state.search.prompt != promptNone {
			return e, nil
		}
		visible := height - 5
		if visible < 1 {
			visible = 1
		}
		if index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.entries), visible); ok {
			state.cursor = index
			state.anchor = index
		}
		return e.openMenuAt(event.X, event.Y)
	}

	if event.Wheel != 0 {
		step := mouseWheelStep(height)
		if event.Wheel > 0 {
			e.scrollCursor(step)
		} else {
			e.scrollCursor(-step)
		}
		return e, nil
	}
	if event.Wheel != 0 || event.Button != MouseButtonLeft {
		return e, nil
	}

	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	if state.search.active {
		index, ok := mouseListIndex(event.Y, 4, state.search.offset, len(state.search.results), visible)
		if !ok {
			return e, nil
		}
		state.search.cursor = index
		if event.Double {
			return e.openSearchResult()
		}
		return e, nil
	}

	index, ok := mouseListIndex(event.Y, 4, state.offset, len(state.entries), visible)
	if !ok {
		return e, nil
	}
	state.cursor = index
	state.anchor = index
	if event.Double {
		return e.activate()
	}
	return e, nil
}

func (e FileExplorer) scrollCursor(delta int) {
	state := e.state
	if state.search.active {
		state.search.cursor = clampMouseIndex(state.search.cursor+delta, len(state.search.results))
		return
	}
	state.cursor = clampMouseIndex(state.cursor+delta, len(state.entries))
	state.anchor = state.cursor
}

func (e FileExplorer) handleInfoMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := e.state
	if event.Wheel != 0 {
		return e, nil
	}
	if event.Button != MouseButtonLeft {
		return e, nil
	}
	box := state.info.view(styles, width, height)
	if mouseOutside(box, width, height, event) {
		state.info = nil
		return e, nil
	}
	line, ok := mousePopupLine(box, width, height, event)
	if !ok {
		return e, nil
	}
	switch {
	case strings.Contains(line, "compute SHA-256"):
		command, started := state.info.startHash()
		if !started {
			return e, nil
		}
		return e, command
	case strings.Contains(line, "esc/i close"):
		state.info = nil
	}
	return e, nil
}

func (e FileExplorer) handlePasteMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := e.state
	if event.Wheel != 0 {
		return e, nil
	}
	if event.Button != MouseButtonLeft {
		return e, nil
	}
	box := state.pasteBox.view(styles, width, height)
	if mouseOutside(box, width, height, event) {
		state.pasteBox = nil
		state.status = "Paste cancelled."
		return e, nil
	}
	line, ok := mousePopupLine(box, width, height, event)
	if !ok {
		return e, nil
	}
	if strings.Contains(line, "paste") && strings.Contains(line, "esc cancel") {
		switch state.pasteBox.handleKey(tea.KeyMsg{Type: tea.KeyEnter}) {
		case pasteActionCancel:
			state.pasteBox = nil
			state.status = "Paste cancelled."
		case pasteActionApplied:
			return e.startPaste()
		}
	}
	return e, nil
}

func (e FileExplorer) handlePromptMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := e.state
	box := e.renderPrompt(styles, width)
	if id, ok := actionBarHitBox(styles, promptActions, box, width, height, event); ok {
		switch id {
		case "apply":
			return e.handlePromptKey(tea.KeyMsg{Type: tea.KeyEnter})
		case "cancel":
			return e.handlePromptKey(tea.KeyMsg{Type: tea.KeyEsc})
		}
		return e, nil
	}
	if event.Wheel != 0 || event.Button != MouseButtonLeft {
		return e, nil
	}
	if mouseOutside(box, width, height, event) {
		state.search.prompt = promptNone
		state.search.text.Clear()
		state.search.notice = ""
		state.status = "Prompt cancelled."
	}
	return e, nil
}

// handleHover updates the pointer highlight without moving the cursor. The
// menu keeps its own highlight, and modal dialogs ignore the pointer.
func (e FileExplorer) handleHover(styles theme.Styles, width, height int, event MouseEvent) Screen {
	state := e.state
	if state.menu != nil {
		return e.handleMenuHover(styles, width, height, event)
	}
	if state.analysisMenu {
		if index, ok := e.analysisMenuTargetAt(styles, width, height, event); ok {
			state.analysisCursor = index
		}
		return e
	}
	if state.deleting || state.info != nil || state.rename != nil ||
		state.moveBox != nil || state.pasteBox != nil || state.term != nil {
		return e
	}
	if action := actionBarHover(styles, explorerNavActions(state.options.NerdFonts), width, event.X, event.Y, 3, event); action != "" {
		state.hoverAction = action
		state.hoverRow = -1
		return e
	}
	state.hoverAction = ""
	visible := height - 5
	if visible < 1 {
		visible = 1
	}
	if state.search.active {
		state.hoverRow = hoverListIndex(event.Y, 4, state.search.offset, len(state.search.results), visible)
		return e
	}
	state.hoverRow = hoverListIndex(event.Y, 4, state.offset, len(state.entries), visible)
	return e
}

// analysisMenuTargetAt maps a pointer cell to a target row. The popup content
// starts one row below its top border, and three rendered rows sit above the
// first target: the title, the target path, and a blank line.
func (e FileExplorer) analysisMenuTargetAt(styles theme.Styles, width, height int, event MouseEvent) (int, bool) {
	box := e.renderAnalysisMenu(styles, width)
	bounds := overlay.Bounds(box, width, height)
	if !bounds.Contains(event.X, event.Y) {
		return 0, false
	}
	row := event.Y - bounds.Top - 1 - 3
	if row < 0 || row >= len(analysisTargets) {
		return 0, false
	}
	return row, true
}
