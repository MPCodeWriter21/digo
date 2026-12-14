package screens

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

// popupScroll keeps the scrolling window of one tall popup. The title and the
// action bar stay pinned; only the body between them moves.
type popupScroll struct {
	offset   int
	capacity int
	total    int
}

// measure records the body size and the rows that fit, then clamps the offset
// so a resize never leaves the body blank.
func (s *popupScroll) measure(total, capacity int) {
	if capacity < 1 {
		capacity = 1
	}
	s.total = total
	s.capacity = capacity
	s.clamp()
}

// window returns the body rows that fit, starting at the offset.
func (s *popupScroll) window(body []string) []string {
	s.total = len(body)
	s.clamp()
	if len(body) == 0 {
		return nil
	}
	start := s.offset
	if start > len(body) {
		start = len(body)
	}
	end := start + s.capacity
	if end > len(body) {
		end = len(body)
	}
	return body[start:end]
}

// scroll moves the window by delta rows.
func (s *popupScroll) scroll(delta int) {
	s.offset += delta
	s.clamp()
}

// page moves the window by one visible page.
func (s *popupScroll) page(delta int) {
	step := s.capacity
	if step < 1 {
		step = 1
	}
	s.scroll(delta * step)
}

// home scrolls to the first body row.
func (s *popupScroll) home() { s.offset = 0 }

// end scrolls to the last page of the body.
func (s *popupScroll) end() {
	s.offset = s.total
	s.clamp()
}

// follow scrolls the least amount that keeps line visible. Field and rule
// cursors call it after they move.
func (s *popupScroll) follow(line int) {
	if line < s.offset {
		s.offset = line
	}
	if line >= s.offset+s.capacity {
		s.offset = line - s.capacity + 1
	}
	s.clamp()
}

// label reports the visible row range, or "" when the whole body fits.
func (s *popupScroll) label() string {
	if s.total <= s.capacity {
		return ""
	}
	end := s.offset + s.capacity
	if end > s.total {
		end = s.total
	}
	return fmt.Sprintf("%d-%d of %d · pgup/pgdown scroll", s.offset+1, end, s.total)
}

// handleKey applies the scroll keys. It reports whether the key was consumed.
func (s *popupScroll) handleKey(key tea.KeyMsg) bool {
	switch key.String() {
	case "pgup":
		s.page(-1)
	case "pgdown":
		s.page(1)
	case "ctrl+home":
		s.home()
	case "ctrl+end":
		s.end()
	default:
		return false
	}
	return true
}

func (s *popupScroll) clamp() {
	maximum := s.total - s.capacity
	if maximum < 0 {
		maximum = 0
	}
	if s.offset > maximum {
		s.offset = maximum
	}
	if s.offset < 0 {
		s.offset = 0
	}
}

// popupWheel applies a wheel event to one popup when the pointer is over it.
// It reports whether the event belonged to the popup.
func popupWheel(scroll *popupScroll, box string, width, height int, event MouseEvent) bool {
	if event.Wheel == 0 {
		return false
	}
	if !mouseOutside(box, width, height, event) {
		scroll.scroll(event.Wheel)
	}
	return true
}
