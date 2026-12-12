package screens

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/overlay"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// ContextMenuItem is one command in a right-click context menu. Section starts
// a new group before the item; the first group needs no label. Disabled items
// stay visible but are skipped by the cursor and drawn muted. Danger items are
// painted with the error color and must open a confirmation, never act
// directly.
type ContextMenuItem struct {
	ID       string
	Label    string
	Shortcut string
	Section  string
	Danger   bool
	Disabled bool
}

// ContextMenu is a placed command popup shared by every list screen. X and Y
// are the content cell that opened it; the popup prefers the cell's lower-right
// corner and flips left or up near an edge.
type ContextMenu struct {
	Title  string
	Items  []ContextMenuItem
	Cursor int
	X      int
	Y      int
}

// NewContextMenu builds a menu with the cursor on the first enabled item.
func NewContextMenu(title string, x, y int, items []ContextMenuItem) *ContextMenu {
	menu := &ContextMenu{Title: title, Items: items, X: x, Y: y}
	menu.Cursor = menu.firstEnabled(0, 1)
	return menu
}

func (m *ContextMenu) firstEnabled(start, delta int) int {
	for index := 0; index < len(m.Items); index++ {
		at := start + index*delta
		if at < 0 || at >= len(m.Items) {
			break
		}
		if !m.Items[at].Disabled {
			return at
		}
	}
	return 0
}

// Move shifts the cursor, skipping disabled items and wrapping at the ends.
func (m *ContextMenu) Move(delta int) {
	if len(m.Items) == 0 {
		return
	}
	if delta < 0 {
		delta = -1
	}
	if delta > 0 {
		delta = 1
	}
	for step := 0; step < len(m.Items); step++ {
		m.Cursor = (m.Cursor + delta + len(m.Items)) % len(m.Items)
		if !m.Items[m.Cursor].Disabled {
			return
		}
	}
	m.Cursor = m.firstEnabled(0, 1)
}

// Selected reports the enabled item under the cursor.
func (m *ContextMenu) Selected() (ContextMenuItem, bool) {
	if m.Cursor < 0 || m.Cursor >= len(m.Items) {
		return ContextMenuItem{}, false
	}
	item := m.Items[m.Cursor]
	if item.Disabled {
		return ContextMenuItem{}, false
	}
	return item, true
}

// contextMenuRow is one rendered line. item is the item index for selectable
// rows and -1 for titles, section labels, separators, and the footer.
type contextMenuRow struct {
	line string
	item int
}

// rows builds the popup lines and the line-to-item map used by hit-testing.
func (m *ContextMenu) rows(styles theme.Styles) []contextMenuRow {
	labelWidth := 0
	hintWidth := 0
	for _, item := range m.Items {
		labelWidth = maxInt(labelWidth, lipgloss.Width(item.Label))
		hintWidth = maxInt(hintWidth, lipgloss.Width(item.Shortcut))
	}
	contentWidth := 2 + labelWidth
	if hintWidth > 0 {
		contentWidth += 2 + hintWidth
	}
	contentWidth = maxInt(contentWidth, lipgloss.Width(m.Title))
	contentWidth = maxInt(contentWidth, lipgloss.Width("enter run  esc close"))

	rows := make([]contextMenuRow, 0, len(m.Items)*2+5)
	rows = append(rows, contextMenuRow{line: styles.Title.Render(truncatePlain(m.Title, contentWidth)), item: -1})
	rows = append(rows, contextMenuRow{line: "", item: -1})

	for index, item := range m.Items {
		if item.Section != "" {
			if index > 0 {
				rows = append(rows, contextMenuRow{
					line: styles.Separator.Render(strings.Repeat("─", contentWidth)),
					item: -1,
				})
			}
			rows = append(rows, contextMenuRow{
				line: styles.Muted.Bold(true).Render(truncatePlain(item.Section, contentWidth)),
				item: -1,
			})
		}

		selected := index == m.Cursor && !item.Disabled
		prefix := "  "
		prefixStyle := styles.Muted
		labelStyle := styles.Body
		hintStyle := styles.Muted
		switch {
		case item.Disabled:
			labelStyle = styles.Muted
		case item.Danger:
			labelStyle = styles.Error
		}
		if selected {
			prefix = "› "
			prefixStyle = styles.Accent
			labelStyle = labelStyle.Bold(true)
			hintStyle = styles.Body
		}
		if selected {
			background := styles.Palette.Selection
			prefixStyle = prefixStyle.Background(background)
			labelStyle = labelStyle.Background(background)
			hintStyle = hintStyle.Background(background)
		}

		label := item.Label + strings.Repeat(" ", maxInt(0, labelWidth-lipgloss.Width(item.Label)))
		line := prefixStyle.Render(prefix) + labelStyle.Render(label)
		if hintWidth > 0 {
			hint := "  " + item.Shortcut +
				strings.Repeat(" ", maxInt(0, hintWidth-lipgloss.Width(item.Shortcut)))
			line += hintStyle.Render(hint)
		}
		rows = append(rows, contextMenuRow{line: line, item: index})
	}

	rows = append(rows, contextMenuRow{line: "", item: -1})
	rows = append(rows, contextMenuRow{
		line: styles.Muted.Render(truncatePlain("enter run  esc close  right click closes", contentWidth)),
		item: -1,
	})
	return rows
}

// View renders the popup.
func (m *ContextMenu) View(styles theme.Styles) string {
	rows := m.rows(styles)
	lines := make([]string, 0, len(rows))
	for _, row := range rows {
		lines = append(lines, row.line)
	}
	return styles.Popup.Render(strings.Join(lines, "\n"))
}

// origin flips the popup left or up when the preferred corner overflows and
// otherwise leaves the final clamp to overlay.PlaceBounds.
func (m *ContextMenu) origin(box string, width, height int) (int, int) {
	lines := strings.Split(box, "\n")
	boxWidth := 0
	for _, line := range lines {
		boxWidth = maxInt(boxWidth, lipgloss.Width(line))
	}
	left := m.X + 1
	if left+boxWidth > width && m.X-boxWidth >= 0 {
		left = m.X - boxWidth
	}
	top := m.Y
	if top+len(lines) > height && m.Y-len(lines) >= 0 {
		top = m.Y - len(lines)
	}
	return left, top
}

// Bounds reports where Overlay places the popup.
func (m *ContextMenu) Bounds(styles theme.Styles, width, height int) overlay.Rect {
	box := m.View(styles)
	left, top := m.origin(box, width, height)
	return overlay.PlaceBounds(box, width, height, left, top)
}

// Overlay draws the popup over base.
func (m *ContextMenu) Overlay(base string, styles theme.Styles, width, height int) string {
	box := m.View(styles)
	left, top := m.origin(box, width, height)
	return overlay.Place(base, box, width, height, left, top)
}

// handleKey drives the menu. It returns the command to run, whether the menu
// must close, and whether the key belonged to the menu.
func (m *ContextMenu) handleKey(key tea.KeyMsg) (string, bool, bool) {
	switch key.String() {
	case "esc", "q":
		return "", true, true
	case "up", "k":
		m.Move(-1)
		return "", false, true
	case "down", "j", "tab":
		m.Move(1)
		return "", false, true
	case "home", "g":
		m.Cursor = m.firstEnabled(0, 1)
		return "", false, true
	case "end", "G":
		m.Cursor = m.firstEnabled(len(m.Items)-1, -1)
		return "", false, true
	case "enter":
		item, ok := m.Selected()
		if !ok {
			return "", false, true
		}
		return item.ID, true, true
	}
	return "", false, true
}

// handleMouse drives hover, wheel, and clicks. It returns the command to run
// and whether the menu must close. Motion only moves the highlight.
func (m *ContextMenu) handleMouse(styles theme.Styles, width, height int, event MouseEvent) (string, bool) {
	if event.Wheel != 0 && !event.Motion {
		m.Move(event.Wheel)
		return "", false
	}
	if event.Motion {
		m.hover(styles, width, height, event)
		return "", false
	}
	if event.Button == MouseButtonRight {
		return "", true
	}
	if event.Button != MouseButtonLeft {
		return "", false
	}
	if !m.Bounds(styles, width, height).Contains(event.X, event.Y) {
		return "", true
	}
	index, ok := m.lineItem(styles, width, height, event)
	if !ok {
		return "", false
	}
	if m.Items[index].Disabled {
		return "", false
	}
	m.Cursor = index
	return m.Items[index].ID, true
}

// hover moves the highlight to the row under the pointer.
func (m *ContextMenu) hover(styles theme.Styles, width, height int, event MouseEvent) {
	index, ok := m.lineItem(styles, width, height, event)
	if !ok || m.Items[index].Disabled {
		return
	}
	m.Cursor = index
}

// lineItem maps a pointer cell to one item.
func (m *ContextMenu) lineItem(styles theme.Styles, width, height int, event MouseEvent) (int, bool) {
	rect := m.Bounds(styles, width, height)
	if !rect.Contains(event.X, event.Y) {
		return 0, false
	}
	rows := m.rows(styles)
	// Bounds measures the styled popup; the border and padding shift the
	// content by one row and two columns.
	row := event.Y - rect.Top - 1
	if row < 0 || row >= len(rows) {
		return 0, false
	}
	item := rows[row].item
	if item < 0 {
		return 0, false
	}
	return item, true
}
