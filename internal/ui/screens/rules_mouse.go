package screens

import (
	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// handleRulesMouse routes the pointer over the rule editor. The clause list
// selects on a click and opens its parameter on a double click; the action bar
// exposes every keyboard command.
func (d DuplicateFinder) handleRulesMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	state := d.state
	editor := state.rules
	if editor == nil {
		return d, nil
	}

	if event.Motion {
		editor.hoverAction = actionBarHover(styles, rulesEditActions, width, event.X, event.Y, rulesHeaderRows-2, event)
		if editor.hoverAction == "" {
			editor.hoverAction = actionBarHover(styles, rulesCloseActions, width, event.X, event.Y, rulesHeaderRows-1, event)
		}
		return d, nil
	}

	if id, ok := actionBarHit(styles, rulesEditActions, width, event.X, event.Y, rulesHeaderRows-2, event); ok {
		editor.hoverAction = ""
		return d.runRulesAction(id)
	}
	if id, ok := actionBarHit(styles, rulesCloseActions, width, event.X, event.Y, rulesHeaderRows-1, event); ok {
		editor.hoverAction = ""
		return d.runRulesAction(id)
	}

	if event.Wheel == 0 && event.Button == MouseButtonRight {
		state.rules = nil
		state.status = "Duplicate rules unchanged."
		return d, nil
	}
	if event.Wheel != 0 {
		editor.move(event.Wheel * mouseWheelStep(height))
		return d, nil
	}
	if event.Button != MouseButtonLeft || editor.edit != nil {
		return d, nil
	}

	start, listHeight := rulesListLayout(editor, height)
	index, ok := mouseListIndex(event.Y, rulesHeaderRows, start, len(editor.positions()), listHeight)
	if !ok {
		return d, nil
	}
	editor.cursor = index
	if event.Double {
		d.startRuleParamEdit()
	}
	return d, nil
}

// runRulesAction applies one action chip, mirroring the keyboard command.
func (d DuplicateFinder) runRulesAction(id string) (Screen, tea.Cmd) {
	state := d.state
	editor := state.rules
	if editor == nil {
		return d, nil
	}
	if editor.edit != nil && id != "cancel" {
		return d, nil
	}

	switch id {
	case "add":
		editor.addClause()
	case "group":
		editor.addGroup()
	case "remove":
		editor.removeClause()
	case "type":
		editor.cycleType(1)
	case "operator":
		editor.toggleOperator()
	case "param":
		d.startRuleParamEdit()
	case "save":
		screen, command, _ := d.saveRulesAndScan()
		return screen, command
	case "reset":
		state.rules = newRuleEditor(state.options)
		state.status = "Duplicate rules reset to the saved rules."
	case "cancel":
		state.rules = nil
		state.status = "Duplicate rules unchanged."
	}
	return d, nil
}
