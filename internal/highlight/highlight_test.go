package highlight

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/termenv"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

func withTrueColor(t *testing.T) {
	t.Helper()
	previous := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previous) })
}

func TestLinesColorsAGoFile(t *testing.T) {
	withTrueColor(t)
	source := []string{
		"package main",
		"",
		"// hello",
		`func main() { println("hi") }`,
	}

	lines, language := Lines("main.go", source, theme.Dark)
	if language != "Go" {
		t.Fatalf("language = %q, want Go", language)
	}
	if len(lines) != len(source) {
		t.Fatalf("lines = %d, want %d", len(lines), len(source))
	}
	for index, line := range lines {
		if plain := ansi.Strip(line); plain != source[index] {
			t.Fatalf("line %d stripped = %q, want %q", index, plain, source[index])
		}
	}
	if !strings.Contains(lines[0], "\x1b[") {
		t.Fatalf("keywords are not colored: %q", lines[0])
	}
	if !strings.Contains(lines[2], "\x1b[") {
		t.Fatalf("comments are not colored: %q", lines[2])
	}
	if !strings.Contains(lines[3], "\x1b[") {
		t.Fatalf("strings are not colored: %q", lines[3])
	}
}

func TestLinesLeavesPlainTextAlone(t *testing.T) {
	lines, language := Lines("notes.txt", []string{"alpha", "beta"}, theme.Dark)
	if lines != nil || language != "" {
		t.Fatalf("plain text returned %v, %q", lines, language)
	}
}

func TestLinesRejectsUnknownORBrokenPalette(t *testing.T) {
	if lines, language := Lines("main.go", []string{"package main"}, theme.Palette{Name: "broken", Foreground: "not-a-colour"}); lines != nil || language != "" {
		t.Fatalf("broken palette returned %v, %q", lines, language)
	}
}

func TestLinesKeepsEmptyAndLastLines(t *testing.T) {
	withTrueColor(t)
	source := []string{"x := 1", "", "", "y := 2"}
	lines, _ := Lines("main.go", source, theme.Light)
	if len(lines) != len(source) {
		t.Fatalf("lines = %d, want %d", len(lines), len(source))
	}
	if plain := ansi.Strip(lines[3]); plain != source[3] {
		t.Fatalf("last line = %q, want %q", plain, source[3])
	}
}

func TestLinesColorsJSONKeysAndStrings(t *testing.T) {
	withTrueColor(t)
	lines, language := Lines("config.json", []string{`{"name": "digo", "count": 3}`}, theme.Dark)
	if language != "JSON" {
		t.Fatalf("language = %q, want JSON", language)
	}
	if !strings.Contains(lines[0], "\x1b[") {
		t.Fatalf("JSON line is not colored: %q", lines[0])
	}
}

func TestLinesRecognizeCommonFileTypes(t *testing.T) {
	withTrueColor(t)
	tests := map[string]string{
		"notes.yaml":   "YAML",
		"config.toml":  "TOML",
		"readme.md":    "markdown",
		"run.sh":       "Bash",
		"script.py":    "Python",
		"app.ts":       "TypeScript",
		"lib.rs":       "Rust",
		"style.css":    "CSS",
		"page.html":    "HTML",
		"query.sql":    "MySQL",
		"settings.ini": "INI",
		"Program.cs":   "C#",
		"Main.java":    "Java",
		"main.c":       "C",
		"main.cpp":     "C++",
		"Dockerfile":   "Docker",
		"Makefile":     "Makefile",
	}
	for name, want := range tests {
		source := "alpha value"
		lines, language := Lines(name, []string{source}, theme.Dark)
		if language != want {
			t.Fatalf("%s language = %q, want %q", name, language, want)
		}
		if len(lines) != 1 || ansi.Strip(lines[0]) != source {
			t.Fatalf("%s lines = %v", name, lines)
		}
	}
}
