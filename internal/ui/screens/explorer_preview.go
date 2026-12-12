package screens

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"

	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/highlight"
	"github.com/MPCodeWriter21/digo-tui/internal/info"
	"github.com/MPCodeWriter21/digo-tui/internal/keymap"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

const (
	// previewDirSamples is how many immediate children the directory preview
	// lists.
	previewDirSamples = 10
	// previewMinWidth is the narrowest panel that still reads well.
	previewMinWidth = 24
	// maxPreviewWrappedLines bounds the wrapped line cache. A 64 MiB read cap
	// at a 20-cell width stays below this; the guard only protects against
	// pathological settings.
	maxPreviewWrappedLines = 200000
)

// previewEvent carries one finished preview load. The Explorer drops it when
// the run or the path moved on.
type previewEvent struct {
	owner ID
	run   int
	path  string
	data  previewData
}

// previewDirEntry is one child shown by the directory preview.
type previewDirEntry struct {
	name  string
	isDir bool
	size  int64
}

// previewData is the loaded, render-ready preview for one path.
type previewData struct {
	path      string
	kind      string
	raw       []string
	lines     []string
	language  string
	truncated bool
	err       error

	// preparedTheme and preparedSyntax record the palette style already
	// applied to lines, so a theme switch can recolor without reloading.
	preparedTheme  string
	preparedSyntax bool
}

// previewState holds the panel state. The loaded data is replaced
// asynchronously; the wrapped cache is rebuilt when the panel width changes.
type previewState struct {
	visible bool
	focused bool

	path    string
	run     int
	loading bool
	data    previewData

	wrapped       []string
	lineNumbers   []int
	wrapWidth     int
	wrapEnabled   bool
	wrapTruncated bool
	scroll        int
	visibleRows   int
}

// reset drops the loaded data and any in-flight load.
func (p *previewState) reset() {
	p.run++
	p.path = ""
	p.loading = false
	p.data = previewData{}
	p.wrapped = nil
	p.lineNumbers = nil
	p.wrapWidth = 0
	p.wrapEnabled = false
	p.wrapTruncated = false
	p.scroll = 0
	p.visibleRows = 0
}

// start loads path asynchronously. A newer load invalidates the older one. The
// palette and syntax flag color the text in the loader goroutine.
func (p *previewState) start(path string, maxBytes int64, syntax bool, palette theme.Palette) tea.Cmd {
	p.run++
	p.path = path
	p.loading = true
	p.data = previewData{path: path}
	p.wrapped = nil
	p.lineNumbers = nil
	p.wrapWidth = 0
	p.wrapEnabled = false
	p.wrapTruncated = false
	p.scroll = 0
	run := p.run
	return func() tea.Msg {
		data := preparePreview(loadPreview(path, maxBytes), syntax, palette)
		return previewEvent{owner: Explorer, run: run, path: path, data: data}
	}
}

// apply adopts a finished load unless a newer one replaced it.
func (p *previewState) apply(event previewEvent) {
	if event.run != p.run || event.path != p.path {
		return
	}
	p.loading = false
	p.data = event.data
	p.wrapped = nil
	p.lineNumbers = nil
	p.wrapWidth = 0
	p.wrapEnabled = false
	p.wrapTruncated = false
	p.scroll = 0
}

// invalidate forces the next sync to reload the current path, such as after an
// external change.
func (p *previewState) invalidate() {
	p.path = ""
}

// wrappedLines wraps or truncates the loaded lines to width and caches the
// result. lineNumbers holds the source line of each row; wrapped continuations
// carry zero.
func (p *previewState) wrappedLines(width int, wrap bool) []string {
	if width < 1 {
		width = 1
	}
	if p.wrapWidth == width && p.wrapEnabled == wrap && p.wrapped != nil {
		return p.wrapped
	}

	lines := make([]string, 0, len(p.data.lines))
	numbers := make([]int, 0, len(p.data.lines))
	truncated := false
	for index, raw := range p.data.lines {
		if len(lines) >= maxPreviewWrappedLines {
			truncated = true
			break
		}
		if !wrap {
			lines = append(lines, ansi.Truncate(raw, width, "…"))
			numbers = append(numbers, index+1)
			continue
		}
		wrapped := ansi.Wrap(raw, width, " ")
		if wrapped == "" {
			lines = append(lines, "")
			numbers = append(numbers, index+1)
			continue
		}
		first := true
		for _, part := range strings.Split(wrapped, "\n") {
			if len(lines) >= maxPreviewWrappedLines {
				truncated = true
				break
			}
			lines = append(lines, part)
			if first {
				numbers = append(numbers, index+1)
				first = false
			} else {
				numbers = append(numbers, 0)
			}
		}
		if truncated {
			break
		}
	}
	p.wrapped = lines
	p.lineNumbers = numbers
	p.wrapWidth = width
	p.wrapEnabled = wrap
	p.wrapTruncated = truncated
	return p.wrapped
}

func (p *previewState) scrollBy(delta int) {
	p.scroll = maxInt(0, p.scroll+delta)
}

func (p *previewState) scrollPage(delta int) {
	rows := p.visibleRows
	if rows < 1 {
		rows = 10
	}
	p.scrollBy(delta * rows)
}

func (p *previewState) scrollBottom() {
	rows := maxInt(1, p.visibleRows)
	p.scroll = maxInt(0, len(p.wrapped)-rows)
}

// modalOpen reports whether a popup owns the keyboard and mouse.
func (s *explorerState) modalOpen() bool {
	return s.menu != nil || s.dialog != nil || s.rename != nil || s.moveBox != nil ||
		s.pasteBox != nil || s.search.prompt != promptNone || s.analysisMenu || s.info != nil
}

// handlePreviewMouse scrolls the panel and focuses it on a click.
func (e FileExplorer) handlePreviewMouse(event MouseEvent) (Screen, tea.Cmd) {
	preview := &e.state.preview
	if event.Wheel != 0 {
		preview.scrollBy(event.Wheel * 3)
		return e, nil
	}
	if event.Button == MouseButtonLeft {
		preview.focused = true
	}
	return e, nil
}

// previewTarget returns the path under the listing cursor. Search results
// follow their own cursor.
func (s *explorerState) previewTarget() (string, bool) {
	if s.search.active {
		if s.search.cursor < 0 || s.search.cursor >= len(s.search.results) {
			return "", false
		}
		return s.search.results[s.search.cursor].Path, true
	}
	entry, ok := s.current()
	if !ok {
		return "", false
	}
	return entry.Path, true
}

// syncPreview starts a load when the panel is visible and the cursor moved.
func (e FileExplorer) syncPreview() tea.Cmd {
	state := e.state
	preview := &state.preview
	if !preview.visible {
		return nil
	}
	path, ok := state.previewTarget()
	if !ok {
		if preview.path != "" {
			preview.reset()
		}
		return nil
	}
	if path == preview.path {
		return nil
	}
	return preview.start(path, state.options.PreviewMaxBytes, state.options.PreviewSyntax, state.options.Palette)
}

// togglePreview shows or hides the panel. Showing keeps the listing focus.
func (e FileExplorer) togglePreview() (Screen, tea.Cmd) {
	if e.state.preview.visible {
		e.hidePreview()
		return e, nil
	}
	e.state.preview.visible = true
	e.state.preview.focused = false
	return e, e.syncPreview()
}

// togglePreviewFocus moves the keyboard into the panel, or back to the
// listing. When the panel is hidden it opens focused.
func (e FileExplorer) togglePreviewFocus() (Screen, tea.Cmd) {
	preview := &e.state.preview
	if !preview.visible {
		preview.visible = true
		preview.focused = true
		return e, e.syncPreview()
	}
	preview.focused = !preview.focused
	return e, nil
}

// hidePreview closes the panel and frees the loaded text.
func (e FileExplorer) hidePreview() {
	e.state.preview.visible = false
	e.state.preview.focused = false
	e.state.preview.reset()
}

// handlePreviewKey routes keys while the preview is visible. It returns false
// when the listing should handle the key.
func (e FileExplorer) handlePreviewKey(key tea.KeyMsg) (Screen, tea.Cmd, bool) {
	preview := &e.state.preview
	if !preview.visible {
		return e, nil, false
	}
	switch e.state.options.Keys.Resolve("explorer", key.String()) {
	case "preview":
		e.hidePreview()
		return e, nil, true
	case "preview_focus":
		next, command := e.togglePreviewFocus()
		return next, command, true
	}
	if !preview.focused {
		return e, nil, false
	}

	switch key.String() {
	case "esc":
		preview.focused = false
	case "j", "down":
		preview.scrollBy(1)
	case "k", "up":
		preview.scrollBy(-1)
	case "pgdown", " ":
		preview.scrollPage(1)
	case "pgup":
		preview.scrollPage(-1)
	case "g", "home":
		preview.scroll = 0
	case "G", "end":
		preview.scrollBottom()
	}
	return e, nil, true
}

// previewPanelSplit returns the panel width in cells when the preview docks to
// the right of the listing. A docked terminal takes precedence.
func (e FileExplorer) previewPanelSplit(width, height int) (int, bool) {
	preview := &e.state.preview
	if !preview.visible {
		return 0, false
	}
	if _, _, split := e.terminalSplit(width, height); split {
		return 0, false
	}
	if height < 8 || width < previewMinWidth*2 {
		return 0, false
	}
	percent := e.state.options.PreviewWidth
	if percent <= 0 {
		percent = config.DefaultPreviewWidth
	}
	panel := clampInt(width*percent/100, previewMinWidth, width-previewMinWidth)
	if panel < previewMinWidth || width-panel < previewMinWidth {
		return 0, false
	}
	return panel, true
}

// joinPreviewSplit puts the preview beside the listing. The base already uses
// the reduced listing width.
func (e FileExplorer) joinPreviewSplit(styles theme.Styles, base string, listWidth, listHeight, panelWidth int) string {
	panel := e.renderPreviewFrame(styles, panelWidth, listHeight)
	if panel == "" {
		return base
	}
	panelLines := strings.Split(panel, "\n")
	baseLines := strings.Split(base, "\n")
	for len(baseLines) < listHeight {
		baseLines = append(baseLines, "")
	}
	baseLines = baseLines[:listHeight]

	for index := 0; index < listHeight; index++ {
		panelLine := ""
		if index < len(panelLines) {
			panelLine = panelLines[index]
		}
		baseLines[index] = padTerminalLine(ansi.Truncate(baseLines[index], listWidth, ""), listWidth) +
			padTerminalLine(panelLine, panelWidth)
	}
	return strings.Join(baseLines, "\n")
}

// preparePreview applies the palette syntax style to a loaded text preview.
// Plain text, directories, and binary previews keep their lines untouched.
func preparePreview(data previewData, syntax bool, palette theme.Palette) previewData {
	data.preparedTheme = palette.Name
	data.preparedSyntax = syntax
	data.language = ""
	if data.raw != nil {
		data.lines = data.raw
	}
	if !syntax || data.kind != "text" || len(data.raw) == 0 {
		return data
	}
	if lines, language := highlight.Lines(data.path, data.raw, palette); lines != nil {
		data.lines = lines
		data.language = language
	}
	return data
}

// refreshHighlight recolors a loaded text preview when the theme or the syntax
// setting changed. The raw lines stay available, so no file read is repeated.
func (p *previewState) refreshHighlight(syntax bool, palette theme.Palette) {
	if p.data.kind != "text" || len(p.data.raw) == 0 {
		return
	}
	if p.data.preparedTheme == palette.Name && p.data.preparedSyntax == syntax {
		return
	}
	p.data = preparePreview(p.data, syntax, palette)
	p.wrapped = nil
	p.lineNumbers = nil
	p.wrapWidth = 0
	p.wrapEnabled = false
	p.wrapTruncated = false
}

// renderPreviewFrame draws the panel at an exact outer size.
func (e FileExplorer) renderPreviewFrame(styles theme.Styles, boxWidth, boxHeight int) string {
	preview := &e.state.preview
	if !preview.visible {
		return ""
	}
	preview.refreshHighlight(e.state.options.PreviewSyntax, styles.Palette)
	innerWidth := maxInt(1, boxWidth-6)
	bodyHeight := maxInt(1, boxHeight-5)

	wrap := e.state.options.PreviewWordWrap
	numbers := e.state.options.PreviewLineNumbers && preview.data.kind == "text"
	gutter := 0
	contentWidth := innerWidth
	if numbers {
		gutter = len(strconv.Itoa(maxInt(1, len(preview.data.lines)))) + 2
		contentWidth = maxInt(1, innerWidth-gutter)
	}
	lines := preview.wrappedLines(contentWidth, wrap)
	maxScroll := maxInt(0, len(lines)-bodyHeight)
	preview.scroll = clampInt(preview.scroll, 0, maxScroll)
	preview.visibleRows = bodyHeight

	end := preview.scroll + bodyHeight
	if end > len(lines) {
		end = len(lines)
	}
	start := preview.scroll
	if start > len(lines) {
		start = len(lines)
	}
	visible := make([]string, 0, end-start)
	for index := start; index < end; index++ {
		row := lines[index]
		if numbers {
			number := 0
			if index < len(preview.lineNumbers) {
				number = preview.lineNumbers[index]
			}
			if number > 0 {
				row = fmt.Sprintf("%*d ", gutter-1, number) + row
			} else {
				row = strings.Repeat(" ", gutter) + row
			}
		}
		visible = append(visible, ansi.Truncate(row, innerWidth, "…"))
	}

	title := "Preview · " + preview.kindLabel()
	if total := len(lines); total > bodyHeight {
		title += fmt.Sprintf("  %d-%d/%d", preview.scroll+1, preview.scroll+len(visible), total)
	}
	content := []string{
		styles.Title.Render(ansi.Truncate(title, innerWidth, "…")),
		styles.Muted.Render(truncatePlain(filepath.ToSlash(preview.path), innerWidth)),
	}
	if preview.loading && len(visible) == 0 {
		content = append(content, styles.Muted.Render("Loading preview..."))
	}
	content = append(content, visible...)
	for len(content) < bodyHeight+2 {
		content = append(content, "")
	}
	hint := e.previewHint(preview)
	content = append(content, styles.Muted.Render(ansi.Truncate(hint, innerWidth, "…")))

	border := styles.Palette.Border
	if preview.focused {
		border = styles.Palette.Accent
	}
	return terminalBox(styles, border, content, innerWidth)
}

// kindLabel names the loaded content in the panel title.
func (p *previewState) kindLabel() string {
	if p.loading && p.data.kind == "" {
		return "loading"
	}
	label := p.data.kind
	switch label {
	case "":
		label = "file"
	case "text":
		if p.data.language != "" {
			label = "text · " + p.data.language
		}
		if p.data.truncated || p.wrapTruncated {
			label += " (truncated)"
		}
	case "directory":
		label = "directory"
	case "binary":
		label = "file info"
	}
	return label
}

// previewHint lists the keys that act on the panel.
func (e FileExplorer) previewHint(preview *previewState) string {
	toggle := e.explorerKeyHint("preview", "p")
	focus := e.explorerKeyHint("preview_focus", "ctrl+p")
	if preview.focused {
		return "j/k scroll  pgup/pgdn page  g/G ends  " + focus + " listing  " + toggle + " hide"
	}
	return toggle + " hide  " + focus + " focus  wheel scrolls"
}

// explorerKeyHint renders the first configured key for one action.
func (e FileExplorer) explorerKeyHint(action, fallback string) string {
	keys := e.state.options.Keys.Keys("explorer", action)
	if len(keys) == 0 {
		return fallback
	}
	return keymap.DisplayKey(keys[0])
}

// loadPreview reads one path into render-ready lines. Text is capped at
// maxBytes; directories are counted while only the first few children keep
// their names.
func loadPreview(path string, maxBytes int64) previewData {
	if maxBytes <= 0 {
		maxBytes = config.DefaultPreviewMaxBytes
	}
	data := previewData{path: path}
	metadata, err := info.Collect(path)
	if err != nil {
		data.kind = "error"
		data.err = err
		data.lines = []string{"Cannot read the path: " + err.Error()}
		return data
	}

	content := info.Probe(path)
	if metadata.Mode.IsDir() || content.Kind == "Directory" {
		data.kind = "directory"
		data.lines = directoryPreviewLines(path, metadata)
		return data
	}

	if content.Kind == "Text" {
		lines, truncated, readErr := readPreviewText(path, maxBytes)
		if readErr != nil {
			data.kind = "error"
			data.err = readErr
			data.lines = []string{"Cannot read the file: " + readErr.Error()}
			return data
		}
		data.kind = "text"
		data.truncated = truncated
		data.lines = lines
		if truncated {
			data.lines = append(data.lines, "", fmt.Sprintf(
				"[preview limited to %s of %s]",
				info.FormatSize(maxBytes), info.FormatSize(metadata.Size)))
		}
		data.raw = data.lines
		return data
	}

	data.kind = "binary"
	data.lines = fileInfoPreviewLines(metadata, content)
	return data
}

// readPreviewText reads at most maxBytes and returns sanitized lines. The cap
// bounds memory: the file can be arbitrarily large.
func readPreviewText(path string, maxBytes int64) ([]string, bool, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, false, err
	}
	defer func() { _ = file.Close() }()

	var buffer bytes.Buffer
	if maxBytes < 64*1024 {
		buffer.Grow(int(maxBytes) + 1)
	} else {
		buffer.Grow(64 * 1024)
	}
	if _, err := io.Copy(&buffer, io.LimitReader(file, maxBytes+1)); err != nil {
		return nil, false, err
	}
	data := buffer.Bytes()
	truncated := int64(len(data)) > maxBytes
	if truncated {
		data = data[:maxBytes]
		// Drop a split multi-byte rune so the last line stays valid UTF-8.
		for attempt := 0; attempt < utf8.UTFMax-1 && len(data) > 0 && !utf8.Valid(data); attempt++ {
			data = data[:len(data)-1]
		}
	}

	text := string(data)
	rawLines := strings.Split(text, "\n")
	lines := make([]string, len(rawLines))
	for index, line := range rawLines {
		line = strings.TrimSuffix(line, "\r")
		lines[index] = cleanPreviewLine(ansi.Strip(line))
	}
	return lines, truncated, nil
}

// cleanPreviewLine expands tabs and drops control bytes that would corrupt the
// terminal screen.
func cleanPreviewLine(line string) string {
	var builder strings.Builder
	builder.Grow(len(line))
	for _, char := range line {
		switch {
		case char == '\t':
			builder.WriteString("    ")
		case char == 0x7f || char < 0x20:
			// Drop remaining control characters.
		default:
			builder.WriteRune(char)
		}
	}
	return builder.String()
}

// directoryPreviewLines summarizes the immediate children. It streams batches
// so a huge directory does not load every entry at once.
func directoryPreviewLines(path string, metadata info.Metadata) []string {
	lines := []string{}
	total, files, dirs := 0, 0, 0
	samples := make([]previewDirEntry, 0, previewDirSamples)
	readErr := error(nil)

	file, err := os.Open(path)
	if err != nil {
		readErr = err
	} else {
		defer func() { _ = file.Close() }()
		for {
			batch, batchErr := file.ReadDir(256)
			for _, entry := range batch {
				total++
				if entry.IsDir() {
					dirs++
				} else {
					files++
				}
				if len(samples) < previewDirSamples {
					size := int64(0)
					if child, statErr := entry.Info(); statErr == nil {
						size = child.Size()
					}
					samples = append(samples, previewDirEntry{
						name: entry.Name(), isDir: entry.IsDir(), size: size,
					})
				}
			}
			if errors.Is(batchErr, io.EOF) {
				break
			}
			if batchErr != nil {
				readErr = batchErr
				break
			}
		}
	}

	lines = append(lines, fmt.Sprintf("%d %s · %d %s · %d %s",
		total, previewCount(total, "entry", "entries"),
		files, previewCount(files, "file", "files"),
		dirs, previewCount(dirs, "directory", "directories")))
	lines = append(lines, fmt.Sprintf("Modified  %s", metadata.ModTime.Format("2006-01-02 15:04:05")))
	if readErr != nil {
		lines = append(lines, "", "Cannot read every entry: "+readErr.Error())
	}
	lines = append(lines, "")
	if total == 0 {
		lines = append(lines, "Empty directory.")
		return lines
	}
	lines = append(lines, "First entries:")
	for _, entry := range samples {
		name := entry.name
		if entry.isDir {
			lines = append(lines, "  "+name+"/")
			continue
		}
		lines = append(lines, fmt.Sprintf("  %s  %s", name, info.FormatSize(entry.size)))
	}
	if total > len(samples) {
		lines = append(lines, fmt.Sprintf("  ... %d more", total-len(samples)))
	}
	return lines
}

// previewCount picks the singular word for one item.
func previewCount(count int, singular, plural string) string {
	if count == 1 {
		return singular
	}
	return plural
}

// fileInfoPreviewLines describes a binary or special file. The metadata panel
// remains the place for the full probe; this keeps the preview readable.
func fileInfoPreviewLines(metadata info.Metadata, content info.Content) []string {
	lines := []string{
		fmt.Sprintf("%-9s %s", "Name", metadata.Name),
		fmt.Sprintf("%-9s %s", "Type", entryTypeLabel(metadata.Mode)),
		fmt.Sprintf("%-9s %s (%d bytes)", "Size", info.FormatSize(metadata.Size), metadata.Size),
		fmt.Sprintf("%-9s %s", "Modified", metadata.ModTime.Format("2006-01-02 15:04:05")),
	}
	if content.Kind != "" {
		lines = append(lines, fmt.Sprintf("%-9s %s", "Kind", content.Kind))
	}
	if content.MIME != "" {
		lines = append(lines, fmt.Sprintf("%-9s %s", "MIME", content.MIME))
	}
	for _, field := range content.Fields {
		lines = append(lines, fmt.Sprintf("%-9s %s", field.Label, field.Value))
	}
	if metadata.Symlink {
		target := metadata.SymlinkTarget
		if metadata.SymlinkBroken {
			target += " (broken)"
		}
		lines = append(lines, fmt.Sprintf("%-9s %s", "Symlink", target))
	}
	lines = append(lines, "", "No text preview for this file type.")
	if content.Message != "" {
		lines = append(lines, content.Message)
	}
	return lines
}
