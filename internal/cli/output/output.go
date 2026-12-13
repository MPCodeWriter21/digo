// Package output owns the shared human table and JSON envelope rendering for
// the command-line interface.
package output

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	xterm "github.com/charmbracelet/x/term"

	"github.com/MPCodeWriter21/digo-tui/internal/cli/schema"
)

const (
	// DefaultWidth is used when the terminal width cannot be read.
	DefaultWidth = 100
	// MinColumnWidth keeps a column readable while a table is narrowed.
	MinColumnWidth = 4
)

// Options configure one Printer.
type Options struct {
	Out      io.Writer
	Err      io.Writer
	JSON     bool
	Quiet    bool
	NoColor  bool
	Progress string
	Now      func() time.Time
	IsTTY    func(io.Writer) bool
	Width    func(io.Writer) int
}

// Printer renders command output. Data goes to Out, notices and progress go to
// Err. JSON mode suppresses every human line.
type Printer struct {
	out         io.Writer
	errOut      io.Writer
	json        bool
	quiet       bool
	color       bool
	progress    string
	now         func() time.Time
	isTTY       func(io.Writer) bool
	width       func(io.Writer) int
	progressing bool
}

// New builds a Printer. Missing hooks fall back to the process terminal.
func New(opts Options) *Printer {
	out := opts.Out
	if out == nil {
		out = os.Stdout
	}
	errOut := opts.Err
	if errOut == nil {
		errOut = os.Stderr
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	isTTY := opts.IsTTY
	if isTTY == nil {
		isTTY = DefaultIsTTY
	}
	width := opts.Width
	if width == nil {
		width = DefaultWidthOf
	}
	progress := strings.ToLower(strings.TrimSpace(opts.Progress))
	if progress == "" {
		progress = "auto"
	}
	color := !opts.NoColor && os.Getenv("NO_COLOR") == "" && isTTY(out)
	return &Printer{
		out:      out,
		errOut:   errOut,
		json:     opts.JSON,
		quiet:    opts.Quiet,
		color:    color,
		progress: progress,
		now:      now,
		isTTY:    isTTY,
		width:    width,
	}
}

// JSON reports whether machine output is enabled.
func (p *Printer) JSON() bool { return p.json }

// Quiet reports whether notices and progress are suppressed.
func (p *Printer) Quiet() bool { return p.quiet }

// Emit prints one JSON envelope. Human mode prints nothing.
func (p *Printer) Emit(command, root string, data any, issues []schema.Issue) error {
	if !p.json {
		return nil
	}
	envelope := schema.Envelope{
		Schema:      schema.Version,
		Command:     command,
		GeneratedAt: p.now().UTC().Format(time.RFC3339),
		Root:        root,
		Data:        data,
		Errors:      issues,
	}
	if envelope.Errors == nil {
		envelope.Errors = []schema.Issue{}
	}
	encoder := json.NewEncoder(p.out)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(envelope); err != nil {
		return fmt.Errorf("write JSON output: %w", err)
	}
	return nil
}

// EmitFatal prints a fatal error envelope. It is a no-op outside JSON mode.
func (p *Printer) EmitFatal(command string, err error) error {
	if !p.json || err == nil {
		return nil
	}
	return p.Emit(command, "", nil, []schema.Issue{{
		Op:      "command",
		Message: err.Error(),
		Fatal:   true,
	}})
}

// Summary prints one human summary line. JSON mode suppresses it.
func (p *Printer) Summary(format string, args ...any) {
	if p.json {
		return
	}
	_, _ = fmt.Fprintf(p.out, format+"\n", args...)
}

// Notice prints one human notice to stderr. JSON and quiet modes suppress it.
func (p *Printer) Notice(format string, args ...any) {
	if p.json || p.quiet {
		return
	}
	_, _ = fmt.Fprintf(p.errOut, format+"\n", args...)
}

// Table renders aligned columns. Human mode only.
func (p *Printer) Table(headers []string, rows [][]string) error {
	if p.json || len(headers) == 0 || len(rows) == 0 {
		return nil
	}
	widths := make([]int, len(headers))
	for index, header := range headers {
		widths[index] = ansi.StringWidth(header)
	}
	for _, row := range rows {
		for index := range headers {
			if index >= len(row) {
				continue
			}
			if width := ansi.StringWidth(row[index]); width > widths[index] {
				widths[index] = width
			}
		}
	}

	limit := p.width(p.out)
	if limit <= 0 {
		limit = DefaultWidth
	}
	total := tableWidth(widths)
	for total > limit {
		widest := widestColumn(widths)
		excess := total - limit
		canShrink := widths[widest] - MinColumnWidth
		if canShrink <= 0 {
			break
		}
		if excess > canShrink {
			excess = canShrink
		}
		widths[widest] -= excess
		total -= excess
	}

	lines := make([]string, 0, len(rows)+1)
	lines = append(lines, p.renderRow(headers, widths, true))
	for _, row := range rows {
		lines = append(lines, p.renderRow(row, widths, false))
	}
	for _, line := range lines {
		if total > limit {
			line = ansi.Truncate(line, limit, "…")
		}
		if _, err := fmt.Fprintln(p.out, line); err != nil {
			return fmt.Errorf("write table: %w", err)
		}
	}
	return nil
}

// Progress paints a transient progress line on stderr when enabled.
func (p *Printer) Progress(format string, args ...any) {
	if !p.progressEnabled() {
		return
	}
	_, _ = fmt.Fprintf(p.errOut, "\r\x1b[K"+format, args...)
	p.progressing = true
}

// ProgressDone clears the transient progress line.
func (p *Printer) ProgressDone() {
	if !p.progressing {
		return
	}
	_, _ = fmt.Fprint(p.errOut, "\r\x1b[K")
	p.progressing = false
}

// ProgressEnabled reports whether progress lines may be painted.
func (p *Printer) ProgressEnabled() bool { return p.progressEnabled() }

func (p *Printer) progressEnabled() bool {
	if p.quiet || p.json {
		return false
	}
	switch p.progress {
	case "off":
		return false
	case "on":
		return true
	default:
		return p.isTTY(p.errOut)
	}
}

func (p *Printer) renderRow(cells []string, widths []int, header bool) string {
	parts := make([]string, 0, len(widths))
	for index, width := range widths {
		cell := ""
		if index < len(cells) {
			cell = cells[index]
		}
		if ansi.StringWidth(cell) > width {
			cell = ansi.Truncate(cell, width, "…")
		}
		if index < len(widths)-1 {
			cell += strings.Repeat(" ", width-ansi.StringWidth(cell))
		}
		if header {
			cell = p.bold(cell)
		}
		parts = append(parts, cell)
	}
	return strings.TrimRight(strings.Join(parts, "  "), " ")
}

func (p *Printer) bold(text string) string {
	if !p.color {
		return text
	}
	return "\x1b[1m" + text + "\x1b[0m"
}

func tableWidth(widths []int) int {
	total := 0
	for _, width := range widths {
		total += width
	}
	if len(widths) > 1 {
		total += 2 * (len(widths) - 1)
	}
	return total
}

func widestColumn(widths []int) int {
	index := 0
	for candidate := 1; candidate < len(widths); candidate++ {
		if widths[candidate] > widths[index] {
			index = candidate
		}
	}
	return index
}

// DefaultIsTTY reports whether w is a terminal.
func DefaultIsTTY(w io.Writer) bool {
	file, ok := w.(*os.File)
	if !ok {
		return false
	}
	return xterm.IsTerminal(file.Fd())
}

// DefaultWidthOf returns the terminal width, then $COLUMNS, then DefaultWidth.
func DefaultWidthOf(w io.Writer) int {
	if file, ok := w.(*os.File); ok {
		if width, _, err := xterm.GetSize(file.Fd()); err == nil && width > 0 {
			return width
		}
	}
	if columns, err := strconv.Atoi(strings.TrimSpace(os.Getenv("COLUMNS"))); err == nil && columns > 0 {
		return columns
	}
	return DefaultWidth
}
