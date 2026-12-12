// Package highlight colors source and configuration files for the Explorer
// preview. Lexers and tokenization come from Chroma; the color style is built
// from the active Digo palette so every theme keeps readable contrast.
package highlight

import (
	"path/filepath"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/lipgloss"

	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// Lines returns a colorized copy of lines and the detected language name. It
// returns nil lines when the file has no known lexer or the palette cannot be
// turned into a Chroma style, so callers can keep the plain text.
func Lines(path string, lines []string, palette theme.Palette) ([]string, string) {
	if len(lines) == 0 {
		return nil, ""
	}
	lexer := lexers.Match(filepath.Base(path))
	if lexer == nil || strings.EqualFold(lexer.Config().Name, "plaintext") {
		return nil, ""
	}
	style, err := styleFor(palette)
	if err != nil {
		return nil, ""
	}
	iterator, err := chroma.Coalesce(lexer).Tokenise(nil, strings.Join(lines, "\n"))
	if err != nil {
		return nil, ""
	}
	renderer := newRenderer(style)
	out := make([]string, len(lines))
	line := 0
	for token := iterator(); token != chroma.EOF; token = iterator() {
		parts := strings.Split(token.Value, "\n")
		for index, part := range parts {
			if index > 0 {
				line++
			}
			if line >= len(out) {
				break
			}
			if part != "" {
				out[line] += renderer.render(token.Type, part)
			}
		}
		if line >= len(out) {
			break
		}
	}
	return out, lexer.Config().Name
}

// styleFor builds a Chroma style from the palette. Comments stay muted and
// italic, keywords use the accent, strings the success color, numbers and
// attributes the warning color, and errors the error color.
func styleFor(palette theme.Palette) (*chroma.Style, error) {
	hex := func(colour lipgloss.Color) string { return string(colour) }
	entries := chroma.StyleEntries{
		chroma.Background: hex(palette.Foreground),

		chroma.Keyword:            hex(palette.Accent),
		chroma.KeywordConstant:    hex(palette.Warning),
		chroma.KeywordDeclaration: hex(palette.Accent),
		chroma.KeywordNamespace:   hex(palette.Accent),
		chroma.KeywordPseudo:      hex(palette.Accent),
		chroma.KeywordReserved:    hex(palette.Accent),
		chroma.KeywordType:        hex(palette.Warning),

		chroma.NameAttribute: hex(palette.Warning),
		chroma.NameBuiltin:   hex(palette.Accent),
		chroma.NameClass:     "bold " + hex(palette.Accent),
		chroma.NameConstant:  hex(palette.Warning),
		chroma.NameDecorator: hex(palette.Warning),
		chroma.NameException: hex(palette.Error),
		chroma.NameFunction:  hex(palette.Accent),
		chroma.NameLabel:     hex(palette.Warning),
		chroma.NameTag:       hex(palette.Accent),
		chroma.NameVariable:  hex(palette.Foreground),

		chroma.LiteralString:       hex(palette.Success),
		chroma.LiteralStringEscape: hex(palette.Warning),
		chroma.LiteralNumber:       hex(palette.Warning),

		chroma.OperatorWord:   hex(palette.Accent),
		chroma.Comment:        "italic " + hex(palette.Muted),
		chroma.CommentPreproc: hex(palette.Accent),
		chroma.CommentSpecial: "bold " + hex(palette.Warning),

		chroma.GenericDeleted:    hex(palette.Error),
		chroma.GenericEmph:       "italic",
		chroma.GenericHeading:    "bold " + hex(palette.Accent),
		chroma.GenericInserted:   hex(palette.Success),
		chroma.GenericStrong:     "bold",
		chroma.GenericSubheading: "bold " + hex(palette.Accent),
		chroma.GenericUnderline:  "underline",

		chroma.Error: hex(palette.Error),
	}
	return chroma.NewStyle("digo-"+palette.Name, entries)
}

// renderer caches one lipgloss style per token type. Chroma types not covered
// by the style keep the terminal foreground.
type renderer struct {
	style *chroma.Style
	cache map[chroma.TokenType]lipgloss.Style
}

func newRenderer(style *chroma.Style) *renderer {
	return &renderer{style: style, cache: make(map[chroma.TokenType]lipgloss.Style)}
}

func (r *renderer) render(token chroma.TokenType, text string) string {
	entry := r.style.Get(token)
	if entry.IsZero() {
		return text
	}
	style, ok := r.cache[token]
	if !ok {
		style = lipgloss.NewStyle()
		if entry.Colour.IsSet() {
			style = style.Foreground(lipgloss.Color(entry.Colour.String()))
		}
		if entry.Bold == chroma.Yes {
			style = style.Bold(true)
		}
		if entry.Italic == chroma.Yes {
			style = style.Italic(true)
		}
		if entry.Underline == chroma.Yes {
			style = style.Underline(true)
		}
		r.cache[token] = style
	}
	return style.Render(text)
}
