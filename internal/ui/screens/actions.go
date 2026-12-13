package screens

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/overlay"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// Action is one clickable chip in a screen action bar.
type Action struct {
	ID    string
	Label string
}

// actionSpan is the half-open cell range of one chip in a rendered bar.
type actionSpan struct {
	ID         string
	Start, End int
}

// renderActionBar draws the chips joined by two spaces and returns the exact
// cell range of every chip. Rendering and hit-testing share this function so a
// click always lands on the chip the user sees. hoverID is drawn with the hover
// background; an empty string draws the idle bar.
func renderActionBar(styles theme.Styles, actions []Action, width int, hoverID string) (string, []actionSpan) {
	if len(actions) == 0 {
		return "", nil
	}
	var builder strings.Builder
	spans := make([]actionSpan, 0, len(actions))
	column := 0
	for index, action := range actions {
		gap := 0
		if index > 0 {
			gap = 2
		}
		style := styles.FooterKey
		if action.ID != "" && action.ID == hoverID {
			style = style.Background(styles.Palette.Selected).Foreground(styles.Palette.Foreground)
		}
		label := style.Render(action.Label)
		size := lipgloss.Width(label)
		if width > 0 && column+gap+size > width {
			break
		}
		if gap > 0 {
			builder.WriteString("  ")
			column += gap
		}
		spans = append(spans, actionSpan{ID: action.ID, Start: column, End: column + size})
		builder.WriteString(label)
		column += size
	}
	return builder.String(), spans
}

// actionAt resolves the chip under a content-relative cell. The bar is one row
// high; callers pass the row they rendered it on.
func actionAt(spans []actionSpan, x int) (string, bool) {
	for _, span := range spans {
		if x >= span.Start && x < span.End {
			return span.ID, true
		}
	}
	return "", false
}

// actionBarHit renders the bar for hit-testing and returns the action under
// the event. It reports false when the event is not a left click on row y.
func actionBarHit(styles theme.Styles, actions []Action, width, x, y, row int, event MouseEvent) (string, bool) {
	if event.Wheel != 0 || event.Button != MouseButtonLeft || event.Y != row {
		return "", false
	}
	_, spans := renderActionBar(styles, actions, width, "")
	return actionAt(spans, x)
}

// actionBarHover resolves a motion event on the action row. A miss returns "",
// which clears the hovered chip.
func actionBarHover(styles theme.Styles, actions []Action, width, x, y, row int, event MouseEvent) string {
	if !event.Motion || y != row {
		return ""
	}
	_, spans := renderActionBar(styles, actions, width, "")
	id, _ := actionAt(spans, x)
	return id
}

// actionBarHitAt maps a click to a chip in a rendered bar. box is the rendered
// popup or view, and left/top place its first cell. The bar is located by its
// exact plain text, so border, padding, and centering offsets cannot drift.
func actionBarHitAt(styles theme.Styles, actions []Action, box string, left, top, x, y int) (string, bool) {
	bar, spans := renderActionBar(styles, actions, 0, "")
	target := ansi.Strip(bar)
	if target == "" {
		return "", false
	}
	lines := strings.Split(ansi.Strip(box), "\n")
	row := y - top
	if row < 0 || row >= len(lines) {
		return "", false
	}
	column := strings.Index(lines[row], target)
	if column < 0 {
		return "", false
	}
	return actionAt(spans, x-left-column)
}

// actionBarHitView maps a click on a full-screen view, which starts at the
// top-left cell of the terminal.
func actionBarHitView(styles theme.Styles, actions []Action, box string, event MouseEvent) (string, bool) {
	if event.Wheel != 0 || event.Button != MouseButtonLeft {
		return "", false
	}
	return actionBarHitAt(styles, actions, box, 0, 0, event.X, event.Y)
}

// actionBarHitBox maps a click on a centered popup.
func actionBarHitBox(styles theme.Styles, actions []Action, box string, width, height int, event MouseEvent) (string, bool) {
	if event.Wheel != 0 || event.Button != MouseButtonLeft {
		return "", false
	}
	bounds := overlay.Bounds(box, width, height)
	return actionBarHitAt(styles, actions, box, bounds.Left, bounds.Top, event.X, event.Y)
}

// actionBarHoverView resolves a motion event on a full-screen action bar.
func actionBarHoverView(styles theme.Styles, actions []Action, box string, event MouseEvent) string {
	if !event.Motion {
		return ""
	}
	id, _ := actionBarHitAt(styles, actions, box, 0, 0, event.X, event.Y)
	return id
}
