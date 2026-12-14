package screens

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/batch"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/input"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

const (
	moveFieldKind = iota
	moveFieldPattern
	moveFieldDestination
	moveFieldCreate
	moveFieldCount
)

// moveDialogActions are the clickable footer buttons.
var moveDialogActions = []Action{
	{ID: "move", Label: "[move]"},
	{ID: "cancel", Label: "[cancel]"},
}

type moveDialog struct {
	root  string
	paths []string

	rules  []batch.MoveRule
	policy batch.MovePolicy

	cursor int
	field  int

	editing bool
	input   input.Model
	scroll  popupScroll

	plan             batch.MovePlan
	planErr          error
	confirmOverwrite bool
	result           batch.MoveResult
	applyErr         error
	status           string
}

func newMoveDialog(root string, paths []string) *moveDialog {
	dialog := &moveDialog{
		root:  root,
		paths: append([]string(nil), paths...),
		rules: []batch.MoveRule{{
			Name: "Catch all", Kind: batch.RuleGlob, Pattern: "*", Destination: "moved/", CreateDirs: true,
		}},
		policy: batch.MoveAbort,
	}
	dialog.rebuild()
	return dialog
}

func (d *moveDialog) rebuild() {
	d.plan, d.planErr = batch.PlanMove(d.paths, batch.MoveOptions{
		Root: d.root, Rules: d.rules, Policy: d.policy,
	}, time.Now())
	d.confirmOverwrite = false
}

func (d *moveDialog) handleKey(key tea.KeyMsg) renameAction {
	if d.editing {
		return d.handleEditKey(key)
	}
	if d.scroll.handleKey(key) {
		return renameActionNone
	}
	switch key.String() {
	case "esc":
		return renameActionCancel
	case "up", "k":
		d.moveRule(-1)
	case "down", "j":
		d.moveRule(1)
	case "home", "g":
		d.cursor = 0
	case "end", "G":
		d.cursor = len(d.rules) - 1
	case "left", "h":
		d.field--
		if d.field < 0 {
			d.field = moveFieldCount - 1
		}
	case "right", "l":
		d.field = (d.field + 1) % moveFieldCount
	case "enter":
		switch d.field {
		case moveFieldKind:
			d.cycleKind()
		case moveFieldCreate:
			d.toggleCreate()
		default:
			d.startEdit()
		}
	case " ":
		if d.field == moveFieldCreate {
			d.toggleCreate()
		}
	case "p":
		d.cyclePolicy()
	case "a":
		d.addRule()
	case "x":
		d.removeRule()
	case "[":
		d.reorderRule(-1)
	case "]":
		d.reorderRule(1)
	case "m":
		return d.apply()
	}
	return renameActionNone
}

func (d *moveDialog) handleEditKey(key tea.KeyMsg) renameAction {
	switch key.String() {
	case "esc":
		d.editing = false
		d.input.Clear()
		d.status = "Edit cancelled."
		return renameActionNone
	case "enter":
		switch d.field {
		case moveFieldPattern:
			d.rules[d.cursor].Pattern = d.input.Value()
		case moveFieldDestination:
			d.rules[d.cursor].Destination = d.input.Value()
		}
		d.editing = false
		d.input.Clear()
		d.rebuild()
		d.status = "Preview updated."
		return renameActionNone
	}
	if d.scroll.handleKey(key) {
		return renameActionNone
	}
	d.input.HandleKey(key)
	return renameActionNone
}

func (d *moveDialog) moveRule(delta int) {
	if len(d.rules) == 0 {
		return
	}
	d.cursor += delta
	if d.cursor < 0 {
		d.cursor = 0
	}
	if d.cursor >= len(d.rules) {
		d.cursor = len(d.rules) - 1
	}
	d.scroll.follow(d.cursor)
}

func (d *moveDialog) cycleKind() {
	if d.rules[d.cursor].Kind == batch.RuleGlob {
		d.rules[d.cursor].Kind = batch.RuleRegex
	} else {
		d.rules[d.cursor].Kind = batch.RuleGlob
	}
	d.rebuild()
}

func (d *moveDialog) toggleCreate() {
	d.rules[d.cursor].CreateDirs = !d.rules[d.cursor].CreateDirs
	d.rebuild()
}

func (d *moveDialog) cyclePolicy() {
	switch d.policy {
	case batch.MoveAbort:
		d.policy = batch.MoveSkip
	case batch.MoveSkip:
		d.policy = batch.MoveSuffix
	case batch.MoveSuffix:
		d.policy = batch.MoveOverwrite
	default:
		d.policy = batch.MoveAbort
	}
	d.rebuild()
	d.status = "Collision policy: " + d.policy.String() + "."
}

func (d *moveDialog) addRule() {
	d.rules = append(d.rules, batch.MoveRule{
		Name: "Rule " + strconv.Itoa(len(d.rules)+1), Kind: batch.RuleGlob, Pattern: "*", CreateDirs: true,
	})
	d.cursor = len(d.rules) - 1
	d.scroll.follow(d.cursor)
	d.rebuild()
	d.status = "Rule added. Edit its pattern and destination."
}

func (d *moveDialog) removeRule() {
	if len(d.rules) <= 1 {
		d.status = "Keep at least one rule."
		return
	}
	copied := make([]batch.MoveRule, 0, len(d.rules)-1)
	copied = append(copied, d.rules[:d.cursor]...)
	copied = append(copied, d.rules[d.cursor+1:]...)
	d.rules = copied
	if d.cursor >= len(d.rules) {
		d.cursor = len(d.rules) - 1
	}
	d.scroll.follow(d.cursor)
	d.rebuild()
	d.status = "Rule removed."
}

func (d *moveDialog) reorderRule(delta int) {
	target := d.cursor + delta
	if target < 0 || target >= len(d.rules) {
		return
	}
	d.rules[d.cursor], d.rules[target] = d.rules[target], d.rules[d.cursor]
	d.cursor = target
	d.scroll.follow(d.cursor)
	d.rebuild()
	d.status = "Rule order changed. The first match wins."
}

func (d *moveDialog) startEdit() {
	d.editing = true
	switch d.field {
	case moveFieldPattern:
		d.input.Set(d.rules[d.cursor].Pattern)
	case moveFieldDestination:
		d.input.Set(d.rules[d.cursor].Destination)
	default:
		d.editing = false
		d.status = "This field is changed with enter or space."
		return
	}
	d.status = "Enter applies the value, esc cancels."
}

func (d *moveDialog) apply() renameAction {
	confirmed := d.confirmOverwrite
	d.rebuild()
	d.confirmOverwrite = confirmed
	if d.planErr != nil {
		d.status = "Fix the rules first: " + d.planErr.Error()
		return renameActionNone
	}
	if d.plan.Policy == batch.MoveAbort && d.plan.Conflicts() > 0 {
		d.status = fmt.Sprintf("Cannot move: %d conflicts or invalid destinations.", d.plan.Conflicts())
		return renameActionNone
	}
	if !d.plan.Ready() {
		d.status = "No entries would move."
		return renameActionNone
	}
	if d.plan.Overwrites() > 0 && d.policy == batch.MoveOverwrite && !d.confirmOverwrite {
		d.confirmOverwrite = true
		d.status = fmt.Sprintf("Press m again to overwrite %d existing files.", d.plan.Overwrites())
		return renameActionNone
	}
	result, err := d.plan.Apply(d.confirmOverwrite)
	d.result = result
	d.applyErr = err
	if err != nil {
		d.status = "Partial move: " + err.Error()
		return renameActionApplied
	}
	d.status = fmt.Sprintf("Moved %d %s.", len(result.Done), plural(len(result.Done), "entry", "entries"))
	return renameActionApplied
}

func (d *moveDialog) view(styles theme.Styles, width, height int) string {
	boxWidth := width - 8
	if boxWidth > 104 {
		boxWidth = 104
	}
	if boxWidth < 44 {
		boxWidth = maxInt(28, width-2)
	}
	textWidth := maxInt(16, boxWidth-4)

	head := []string{
		styles.Title.Render("Batch move"),
		styles.Muted.Render(truncatePlain(fmt.Sprintf(
			"%d selected  ·  policy %s  ·  first match wins", len(d.paths), d.policy), textWidth)),
		"",
	}

	body := make([]string, 0, len(d.rules)+len(d.plan.Changes)+8)
	for index, rule := range d.rules {
		prefix := "  "
		style := styles.Body
		if index == d.cursor {
			prefix = styles.Accent.Render("› ")
			style = styles.Accent
		}
		kind := rule.Kind.String()
		create := "mkdir"
		if !rule.CreateDirs {
			create = "no-mkdir"
		}
		line := fmt.Sprintf("%d. %-5s  %-24s → %-24s %s",
			index+1, kind, rule.Pattern, rule.Destination, create)
		body = append(body, prefix+style.Render(truncatePlain(line, textWidth)))
	}
	if len(d.rules) == 0 {
		body = append(body, styles.Warning.Render("No rules. Press a to add one."))
	}

	if len(d.rules) > 0 {
		rule := d.rules[d.cursor]
		fieldLabel := []string{"Kind", "Pattern", "Destination", "Create dirs"}[d.field]
		value := ""
		switch d.field {
		case moveFieldKind:
			value = rule.Kind.String()
		case moveFieldPattern:
			value = rule.Pattern
		case moveFieldDestination:
			value = rule.Destination
		case moveFieldCreate:
			value = onOff(rule.CreateDirs)
		}
		if d.editing {
			value = d.input.View(maxInt(8, textWidth-2))
		}
		body = append(body, styles.Muted.Render(truncatePlain(
			fmt.Sprintf("Field: %s · left/right changes field · enter edits", fieldLabel), textWidth)),
			styles.Body.Render(truncatePlain("  "+value, textWidth)))
	}

	body = append(body, "")
	switch {
	case d.planErr != nil:
		body = append(body, styles.Error.Render(truncatePlain(d.planErr.Error(), textWidth)))
	case d.plan.Conflicts() > 0:
		body = append(body, styles.Warning.Render(truncatePlain(
			fmt.Sprintf("%d conflicts or invalid destinations", d.plan.Conflicts()), textWidth)))
	default:
		body = append(body, styles.Muted.Render(truncatePlain(
			fmt.Sprintf("%d entries, %d unmatched", len(d.plan.Changes), len(d.plan.Unmatched())), textWidth)))
	}

	body = append(body, styles.Muted.Bold(true).Render("Preview"))
	groups := make(map[int][]batch.MoveChange, len(d.rules)+1)
	for _, change := range d.plan.Changes {
		key := change.Rule
		if change.Status == batch.StatusUnmatched {
			key = -1
		}
		groups[key] = append(groups[key], change)
	}
	renderChange := func(change batch.MoveChange) {
		marker := "  "
		style := styles.Muted
		reason := ""
		switch change.Status {
		case batch.StatusOK:
			marker = styles.Success.Render("✓ ")
		case batch.StatusOverwrite:
			marker = styles.Warning.Render("overwrite ")
		case batch.StatusUnchanged:
			marker = "· "
		case batch.StatusSkip:
			marker = styles.Warning.Render("skip ")
			reason = " · " + change.Reason
		case batch.StatusConflict, batch.StatusInvalid:
			marker = styles.Error.Render("! ")
			reason = " · " + change.Reason
		case batch.StatusUnmatched:
			reason = " · stays"
		}
		old := filepath.ToSlash(change.Old)
		next := filepath.ToSlash(change.New)
		if change.Status == batch.StatusUnmatched {
			next = "(stays)"
		}
		line := "  " + old + "  →  " + next + reason
		body = append(body, marker+style.Render(truncatePlain(line, maxInt(12, width-6))))
	}
	appendGroup := func(label string, changes []batch.MoveChange) {
		if len(changes) == 0 {
			return
		}
		body = append(body, styles.Muted.Bold(true).Render(truncatePlain("  "+label, textWidth)))
		for _, change := range changes {
			renderChange(change)
		}
	}
	for index, rule := range d.rules {
		label := rule.Name
		if label == "" {
			label = "Rule " + strconv.Itoa(index+1)
		}
		appendGroup(label, groups[index])
	}
	appendGroup("Unmatched", groups[-1])

	footLines := 4
	if d.status != "" {
		footLines++
	}
	d.scroll.measure(len(body), height-2-len(head)-footLines)

	foot := make([]string, 0, 6)
	foot = append(foot, styles.Muted.Render(truncatePlain(d.scroll.label(), textWidth)))
	if d.status != "" {
		foot = append(foot, styles.Warning.Render(truncatePlain(d.status, textWidth)))
	}
	hints := "enter edit  ←/→ field  pgup/pgdown scroll  a add  x remove  [ ] reorder  p policy  m move  esc cancel"
	foot = append(foot, styles.Muted.Render(truncatePlain(hints, textWidth)), "")
	bar, _ := renderActionBar(styles, moveDialogActions, textWidth, "")
	foot = append(foot, bar)

	lines := append([]string(nil), head...)
	lines = append(lines, d.scroll.window(body)...)
	lines = append(lines, foot...)
	return styles.Popup.Width(boxWidth).Render(strings.Join(lines, "\n"))
}
