// Package input implements the single-line text field shared by every prompt
// and dialog. It keeps a rune cursor, sanitizes pasted text, and scrolls
// horizontally so the caret stays visible in a narrow field.
package input

import (
	"strings"
	"unicode"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// Caret is the rune drawn at the cursor position.
const Caret = "_"

// Model is one editable single-line value.
type Model struct {
	value  []rune
	cursor int
	offset int
}

// New builds a model holding value with the cursor at the end.
func New(value string) Model {
	var model Model
	model.Set(value)
	return model
}

// Set replaces the value, moves the cursor to the end, and resets the scroll.
func (m *Model) Set(value string) {
	m.value = []rune(Sanitize(value))
	m.cursor = len(m.value)
	m.offset = 0
}

// Value returns the current text.
func (m *Model) Value() string { return string(m.value) }

// Len returns the number of runes in the value.
func (m *Model) Len() int { return len(m.value) }

// Cursor returns the rune index of the caret.
func (m *Model) Cursor() int { return m.cursor }

// SetCursor moves the caret to index, clamped to the value.
func (m *Model) SetCursor(index int) {
	if index < 0 {
		index = 0
	}
	if index > len(m.value) {
		index = len(m.value)
	}
	m.cursor = index
}

// Clear empties the value and resets the cursor.
func (m *Model) Clear() {
	m.value = nil
	m.cursor = 0
	m.offset = 0
}

// Insert adds text at the caret. Line breaks and tabs become one space each,
// and remaining control characters are dropped, so a bracketed paste cannot
// store an invisible character in a file name.
func (m *Model) Insert(text string) {
	clean := []rune(Sanitize(text))
	if len(clean) == 0 {
		return
	}
	next := make([]rune, 0, len(m.value)+len(clean))
	next = append(next, m.value[:m.cursor]...)
	next = append(next, clean...)
	next = append(next, m.value[m.cursor:]...)
	m.value = next
	m.cursor += len(clean)
}

// HandleKey applies one editing key and reports whether it was consumed.
// Navigation, deletion, and printable input are handled; enter, esc, and
// other non-editing keys are left to the owning screen.
func (m *Model) HandleKey(key tea.KeyMsg) bool {
	switch key.Type {
	case tea.KeyRunes:
		m.Insert(string(key.Runes))
		return true
	case tea.KeySpace:
		m.Insert(" ")
		return true
	case tea.KeyLeft:
		m.moveCursor(-1)
		return true
	case tea.KeyRight:
		m.moveCursor(1)
		return true
	case tea.KeyCtrlLeft:
		m.moveWord(-1)
		return true
	case tea.KeyCtrlRight:
		m.moveWord(1)
		return true
	case tea.KeyHome, tea.KeyCtrlA:
		m.cursor = 0
		return true
	case tea.KeyEnd, tea.KeyCtrlE:
		m.cursor = len(m.value)
		return true
	case tea.KeyBackspace:
		if m.cursor > 0 {
			m.value = append(m.value[:m.cursor-1], m.value[m.cursor:]...)
			m.cursor--
		}
		return true
	case tea.KeyDelete:
		if m.cursor < len(m.value) {
			m.value = append(m.value[:m.cursor], m.value[m.cursor+1:]...)
		}
		return true
	case tea.KeyCtrlU:
		m.Clear()
		return true
	case tea.KeyCtrlW:
		start := m.wordsBack(m.cursor)
		end := m.cursor
		if end >= len(m.value) || unicode.IsSpace(m.value[end]) {
			for end < len(m.value) && unicode.IsSpace(m.value[end]) {
				end++
			}
		}
		m.value = append(m.value[:start], m.value[end:]...)
		m.cursor = start
		return true
	}
	return false
}

// Sanitize keeps printable text only. CRLF counts as one line break; line and
// paragraph separators and tabs become one space each; remaining C0 and C1
// control characters are dropped.
func Sanitize(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	text = strings.ReplaceAll(text, "\n\r", "\n")
	var builder strings.Builder
	for _, r := range text {
		switch {
		case r == '\r' || r == '\n' || r == '\v' || r == '\f' ||
			r == '\t' || r == '\u0085' || r == '\u2028' || r == '\u2029':
			builder.WriteRune(' ')
		case unicode.IsControl(r):
			continue
		default:
			builder.WriteRune(r)
		}
	}
	return builder.String()
}

// View renders the visible window with the caret at its real position. The
// text scrolls horizontally so the caret stays inside width cells.
func (m *Model) View(width int) string {
	if width < 1 {
		width = 1
	}
	if m.cursor < m.offset {
		m.offset = m.cursor
	}
	for m.offset < m.cursor && lipgloss.Width(string(m.value[m.offset:m.cursor]))+1 > width {
		m.offset++
	}

	var builder strings.Builder
	column := 0
	placed := false
	for index := m.offset; index < len(m.value); index++ {
		if index == m.cursor {
			if column+1 > width {
				break
			}
			builder.WriteString(Caret)
			column++
			placed = true
		}
		size := lipgloss.Width(string(m.value[index]))
		if column+size > width {
			break
		}
		builder.WriteRune(m.value[index])
		column += size
	}
	if !placed && column < width {
		builder.WriteString(Caret)
	}
	return builder.String()
}

// moveCursor shifts the caret by delta runes.
func (m *Model) moveCursor(delta int) {
	m.SetCursor(m.cursor + delta)
}

// moveWord shifts the caret to the start or end of the neighbouring word.
func (m *Model) moveWord(delta int) {
	if delta < 0 {
		m.cursor = m.wordsBack(m.cursor)
		return
	}
	index := m.cursor
	for index < len(m.value) && unicode.IsSpace(m.value[index]) {
		index++
	}
	for index < len(m.value) && !unicode.IsSpace(m.value[index]) {
		index++
	}
	m.cursor = index
}

// wordsBack returns the index where the word before cursor starts.
func (m *Model) wordsBack(cursor int) int {
	index := cursor
	for index > 0 && unicode.IsSpace(m.value[index-1]) {
		index--
	}
	for index > 0 && !unicode.IsSpace(m.value[index-1]) {
		index--
	}
	return index
}
