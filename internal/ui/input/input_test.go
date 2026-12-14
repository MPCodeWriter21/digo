package input

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func key(kind tea.KeyType) tea.KeyMsg { return tea.KeyMsg{Type: kind} }

func typed(text string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(text)}
}

func TestPasteSanitizesControlCharacters(t *testing.T) {
	var model Model
	model.HandleKey(typed("foo\r\nbar"))
	if got := model.Value(); got != "foo bar" {
		t.Fatalf("pasted value = %q, want %q", got, "foo bar")
	}
	if model.Cursor() != len([]rune("foo bar")) {
		t.Fatalf("cursor = %d", model.Cursor())
	}

	var typedModel Model
	for _, r := range "foo bar" {
		typedModel.HandleKey(typed(string(r)))
	}
	if typedModel.Value() != model.Value() {
		t.Fatalf("typed %q != pasted %q", typedModel.Value(), model.Value())
	}

	var dirty Model
	dirty.HandleKey(typed("a\x00b\tc\x1bd"))
	if got := dirty.Value(); got != "ab cd" {
		t.Fatalf("control characters survived: %q", got)
	}
}

func TestEditKeysMoveAndDeleteAtTheCaret(t *testing.T) {
	model := New("abc")
	model.SetCursor(1)
	model.HandleKey(typed("X"))
	if got := model.Value(); got != "aXbc" {
		t.Fatalf("insert = %q", got)
	}
	if model.Cursor() != 2 {
		t.Fatalf("cursor after insert = %d", model.Cursor())
	}
	model.HandleKey(key(tea.KeyBackspace))
	if got := model.Value(); got != "abc" {
		t.Fatalf("backspace = %q", got)
	}
	model.HandleKey(key(tea.KeyDelete))
	if got := model.Value(); got != "ac" {
		t.Fatalf("delete = %q", got)
	}
	model.HandleKey(key(tea.KeyHome))
	if model.Cursor() != 0 {
		t.Fatalf("home cursor = %d", model.Cursor())
	}
	model.HandleKey(key(tea.KeyEnd))
	if model.Cursor() != 2 {
		t.Fatalf("end cursor = %d", model.Cursor())
	}
	model.HandleKey(key(tea.KeyCtrlU))
	if model.Value() != "" || model.Cursor() != 0 {
		t.Fatalf("ctrl+u left %q at %d", model.Value(), model.Cursor())
	}
}

func TestWordEditing(t *testing.T) {
	model := New("alpha beta gamma")
	model.HandleKey(key(tea.KeyCtrlLeft))
	if model.Cursor() != 11 {
		t.Fatalf("ctrl+left cursor = %d, want 11", model.Cursor())
	}
	model.HandleKey(key(tea.KeyCtrlLeft))
	if model.Cursor() != 6 {
		t.Fatalf("ctrl+left cursor = %d, want 6", model.Cursor())
	}
	model.HandleKey(key(tea.KeyCtrlRight))
	if model.Cursor() != 10 {
		t.Fatalf("ctrl+right cursor = %d, want 10", model.Cursor())
	}
	model.HandleKey(key(tea.KeyCtrlW))
	if got := model.Value(); got != "alpha gamma" {
		t.Fatalf("ctrl+w = %q", got)
	}
	if model.Cursor() != 6 {
		t.Fatalf("ctrl+w cursor = %d", model.Cursor())
	}
}

func TestNonEditingKeysPassThrough(t *testing.T) {
	model := New("keep")
	for _, kind := range []tea.KeyType{tea.KeyEnter, tea.KeyEsc, tea.KeyTab, tea.KeyPgUp, tea.KeyF2} {
		if model.HandleKey(key(kind)) {
			t.Fatalf("%s was consumed", kind)
		}
	}
	if model.Value() != "keep" {
		t.Fatalf("value changed to %q", model.Value())
	}
}

func TestViewKeepsCaretVisible(t *testing.T) {
	model := New("abcdefghij")
	model.SetCursor(3)
	view := model.View(20)
	if !strings.Contains(view, Caret) {
		t.Fatalf("view has no caret: %q", view)
	}
	if !strings.HasPrefix(view, "abc"+Caret+"d") {
		t.Fatalf("caret is not at the cursor: %q", view)
	}

	model.SetCursor(0)
	view = model.View(20)
	if !strings.HasPrefix(view, Caret+"a") {
		t.Fatalf("caret is not at the start: %q", view)
	}

	model.SetCursor(10)
	view = model.View(4)
	if !strings.Contains(view, Caret) {
		t.Fatalf("caret scrolled out of a narrow field: %q", view)
	}
	if strings.Contains(view, "a") || strings.Contains(view, "b") {
		t.Fatalf("narrow field did not scroll: %q", view)
	}
}

func TestSetSanitizesSeedValues(t *testing.T) {
	model := New("a\nb")
	if model.Value() != "a b" {
		t.Fatalf("seed = %q", model.Value())
	}
	if model.Cursor() != 3 {
		t.Fatalf("cursor = %d", model.Cursor())
	}
}
