package screens

import (
	"fmt"
	"os"
	"os/exec"
	"reflect"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/MPCodeWriter21/digo-tui/internal/config"
	"github.com/MPCodeWriter21/digo-tui/internal/keymap"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/overlay"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// SettingsOptions configure the editable settings screen.
type SettingsOptions struct {
	Config       config.Config
	Path         string
	Save         func(config.Config) error
	Load         func() (config.Config, error)
	Themes       []string
	StartScreens []string
	Keys         keymap.Map
}

// SettingsSaved reports a configuration that was validated and written. The
// router applies it live, the same way it applies an external reload.
type SettingsSaved struct {
	Config config.Config
	Keys   keymap.Map
}

// SettingsReloaded reports a configuration file that was edited outside the
// TUI and parsed again. The router applies the keymap and palette; the Settings
// form adopts the reloaded values.
type SettingsReloaded struct {
	Config config.Config
	Keys   keymap.Map
}

// SettingsEditorDone reports that the external editor exited.
type SettingsEditorDone struct {
	Err error
}

// ThemePreview asks the router to apply a palette immediately, so the theme
// picker previews before the configuration is saved.
type ThemePreview struct {
	Name string
}

func previewTheme(name string) tea.Cmd {
	return func() tea.Msg { return ThemePreview{Name: name} }
}

// settingsActions are the clickable footer buttons. The save label carries the
// number of unsaved fields.
func settingsActions(changed int) []Action {
	save := "[save]"
	if changed > 0 {
		save = fmt.Sprintf("[save (%d)]", changed)
	}
	return []Action{
		{ID: "save", Label: save},
		{ID: "revert", Label: "[revert]"},
		{ID: "defaults", Label: "[defaults]"},
	}
}

type settingKind int

const (
	settingBool settingKind = iota
	settingChoice
	settingInt
	settingFloat
	settingList
	settingText
	settingReadOnly
)

type settingField struct {
	Key   string
	Label string
	Kind  settingKind
	Hint  string
}

// settingGroup is one collapsible section of the form. Fields keep their
// declaration order inside the group.
type settingGroup struct {
	Key    string
	Title  string
	Fields []settingField
}

// settingEntry is one visible row: a group header when fieldIndex is -1,
// otherwise a field inside that group.
type settingEntry struct {
	groupIndex int
	fieldIndex int
}

func (e settingEntry) header() bool { return e.fieldIndex < 0 }

// settingGroups is the order the Settings tab renders. Empty groups are not
// allowed; every field belongs to exactly one group.
var settingGroups = []settingGroup{
	{Key: "interface", Title: "Interface", Fields: []settingField{
		{Key: "theme", Label: "Theme", Kind: settingChoice, Hint: "enter opens the theme picker with live preview"},
		{Key: "ui.theme_dir", Label: "Theme directory", Kind: settingText, Hint: "custom palette TOML files; empty uses the user config dir/themes"},
		{Key: "start_screen", Label: "Start screen", Kind: settingChoice, Hint: "left/right cycles the startup tab"},
		{Key: "ui.nerd_fonts", Label: "Nerd fonts", Kind: settingBool, Hint: "space toggles nerd font icons"},
		{Key: "ui.mouse", Label: "Mouse", Kind: settingBool, Hint: "space toggles mouse support, chips, and hover immediately on save"},
		{Key: "keymap", Label: "Keybindings", Kind: settingReadOnly, Hint: "read-only; edit the [keys] tables in the configuration file and restart"},
	}},
	{Key: "explorer", Title: "Explorer", Fields: []settingField{
		{Key: "ui.show_hidden", Label: "Show hidden", Kind: settingBool, Hint: "space toggles hidden files in the Explorer"},
		{Key: "ui.preview_enabled", Label: "Preview panel", Kind: settingBool, Hint: "space opens the file preview on startup"},
		{Key: "ui.preview_width", Label: "Preview width", Kind: settingInt, Hint: "percent of the screen, 15 to 60; left/right adjust by 5"},
		{Key: "ui.preview_word_wrap", Label: "Preview word wrap", Kind: settingBool, Hint: "space wraps long preview lines instead of truncating them"},
		{Key: "ui.preview_line_numbers", Label: "Preview line numbers", Kind: settingBool, Hint: "space shows gutter line numbers for text previews"},
		{Key: "ui.preview_syntax", Label: "Preview syntax", Kind: settingBool, Hint: "space colors recognized source and configuration files"},
		{Key: "ui.preview_max_bytes", Label: "Preview byte cap", Kind: settingInt, Hint: "bytes read from a text file; 0 uses 1 MiB"},
	}},
	{Key: "analysis", Title: "Analysis", Fields: []settingField{
		{Key: "analysis.max_depth", Label: "Scan depth", Kind: settingInt, Hint: "0 means unlimited; left/right adjust by one"},
		{Key: "analysis.workers", Label: "Scan workers", Kind: settingInt, Hint: "0 means one per CPU; left/right adjust by one"},
		{Key: "analysis.overview_top", Label: "Overview rows", Kind: settingInt, Hint: "file types, largest files, and special directories listed"},
	}},
	{Key: "duplicates", Title: "Duplicates", Fields: []settingField{
		{Key: "duplicates.strategy", Label: "Duplicate strategy", Kind: settingChoice, Hint: "left/right cycles the matching strategy"},
		{Key: "duplicates.rules", Label: "Duplicate rules", Kind: settingReadOnly, Hint: "read-only here; press R in the Duplicates tab to edit and run rules"},
		{Key: "duplicates.scope", Label: "Duplicate scope", Kind: settingChoice, Hint: "left/right cycles files, directories, or both"},
		{Key: "duplicates.sample_bytes", Label: "Sample bytes", Kind: settingInt, Hint: "bytes sampled per end; enter accepts suffixes"},
		{Key: "duplicates.min_size", Label: "Minimum size", Kind: settingInt, Hint: "smaller files are skipped; enter accepts suffixes"},
		{Key: "duplicates.media_fuzzy", Label: "Media fuzzy", Kind: settingBool, Hint: "space enables similar-title matching for media-name"},
		{Key: "duplicates.fuzzy_threshold", Label: "Fuzzy threshold", Kind: settingFloat, Hint: "0 to 1; left/right adjust by 0.05"},
		{Key: "duplicates.cross_extension", Label: "Cross extension", Kind: settingBool, Hint: "space groups media titles across container formats"},
		{Key: "duplicates.media_tokens", Label: "Media tokens", Kind: settingList, Hint: "comma-separated release tags to strip"},
	}},
	{Key: "temp", Title: "Temp files", Fields: []settingField{
		{Key: "temp.use_builtin_patterns", Label: "Builtin temp patterns", Kind: settingBool, Hint: "space toggles the built-in temp-file patterns"},
		{Key: "temp.patterns", Label: "Temp patterns", Kind: settingList, Hint: "comma-separated extra glob patterns"},
	}},
	{Key: "terminal", Title: "Terminal", Fields: []settingField{
		{Key: "terminal.shell", Label: "Terminal shell", Kind: settingText, Hint: "shell run by t; empty uses $SHELL or COMSPEC"},
		{Key: "terminal.mode", Label: "Terminal docking", Kind: settingChoice, Hint: "left/right cycles floating, bottom, and right"},
		{Key: "terminal.scrollback", Label: "Terminal scrollback", Kind: settingInt, Hint: "lines kept above the screen; 0 uses 2000"},
	}},
	{Key: "deletion", Title: "Deletion", Fields: []settingField{
		{Key: "delete.use_trash", Label: "Use trash", Kind: settingBool, Hint: "space switches between trash and permanent deletion"},
	}},
}

// settingFields is the declaration-order flat view used by value helpers and
// tests. The cursor indexes visible entries, not this slice.
var settingFields = flattenSettingGroups()

func flattenSettingGroups() []settingField {
	total := 0
	for _, group := range settingGroups {
		total += len(group.Fields)
	}
	fields := make([]settingField, 0, total)
	for _, group := range settingGroups {
		fields = append(fields, group.Fields...)
	}
	return fields
}

var duplicateStrategyChoices = []string{
	"size-samples", "full-hash", "full-bytes", "name", "media-name", "media-name-fuzzy",
}

var duplicateScopeChoices = []string{"files", "directories", "both"}

var terminalModeChoices = []string{"floating", "bottom", "right"}

type settingsState struct {
	original config.Config
	form     config.Config
	path     string
	save     func(config.Config) error
	load     func() (config.Config, error)
	themes   []string
	screens  []string
	keys     keymap.Map

	cursor  int
	offset  int
	hover   int
	editing bool
	input   string
	status  string
	err     error
	// collapsed holds the group keys the user folded away. A filter ignores
	// the collapse state so every match stays reachable.
	collapsed map[string]bool
	// filter is the committed query; filterDraft is the live query while the
	// prompt is open. filtering reports whether the prompt owns the keyboard.
	filter      string
	filterDraft string
	filtering   bool
	// previewed is the palette currently applied by the router.
	previewed string
	// themePicker is open while the theme list is being browsed.
	themePicker *themePicker
	// confirmEditor is set when the external editor was requested with an
	// unsaved form; the second press confirms.
	confirmEditor bool
	// editor resolves the editor command; tests replace it.
	editor func() (string, []string, bool)
}

// themePicker is a scrollable theme list. Moving the cursor previews the
// highlighted palette; enter commits it to the form and esc restores the
// palette that was active when the picker opened.
type themePicker struct {
	original string
	cursor   int
	offset   int
}

// Settings is the editable configuration screen.
type SettingsScreen struct {
	state *settingsState
}

// NewSettings builds the settings screen.
func NewSettings(options SettingsOptions) Screen {
	state := &settingsState{
		original:  options.Config,
		form:      options.Config,
		path:      options.Path,
		save:      options.Save,
		load:      options.Load,
		themes:    options.Themes,
		screens:   options.StartScreens,
		keys:      options.Keys,
		collapsed: make(map[string]bool),
		hover:     -1,
		previewed: options.Config.Theme,
		editor:    editorCommand,
	}
	// Start on the first field rather than its group header, so enter edits
	// the value immediately.
	if entries := state.entries(); len(entries) > 1 {
		state.cursor = 1
	}
	return SettingsScreen{state: state}
}

// Init implements Screen.
func (s SettingsScreen) Init() tea.Cmd { return nil }

// Bindings implements HelpProvider.
func (s SettingsScreen) Bindings() []HelpBinding {
	keys := s.state.keys
	return []HelpBinding{
		{Keys: HelpKeys(keys, "settings", "move_down", "move_up"), Description: "move down / up"},
		{Keys: HelpKeys(keys, "settings", "previous_group", "next_group"), Description: "previous / next group"},
		{Keys: HelpKeys(keys, "settings", "activate"), Description: "edit, cycle, or fold the section"},
		{Keys: HelpKeys(keys, "settings", "toggle"), Description: "toggle a boolean or fold the section"},
		{Keys: HelpKeys(keys, "settings", "decrease", "increase"), Description: "cycle or adjust the value"},
		{Keys: HelpKeys(keys, "settings", "filter"), Description: "filter settings"},
		{Keys: HelpKeys(keys, "settings", "save"), Description: "validate and save"},
		{Keys: HelpKeys(keys, "settings", "defaults"), Description: "load defaults"},
		{Keys: HelpKeys(keys, "settings", "revert"), Description: "revert unsaved changes"},
		{Keys: HelpKeys(keys, "settings", "edit_file"), Description: "open the config file in $EDITOR"},
	}
}

// CapturesTextInput reports whether a value or the filter is being edited.
func (s SettingsScreen) CapturesTextInput() bool {
	return s.state != nil && (s.state.editing || s.state.filtering)
}

// Update implements Screen.
func (s SettingsScreen) Update(msg tea.Msg) (Screen, tea.Cmd) {
	switch event := msg.(type) {
	case SettingsEditorDone:
		return s.handleEditorDone(event)
	case SettingsReloaded:
		s.adoptReloaded(event)
		return s, nil
	}
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return s, nil
	}
	state := s.state
	if state.themePicker != nil {
		return s.handleThemePickerKey(key)
	}
	if state.filtering {
		return s.handleFilterKey(key)
	}
	if state.editing {
		return s.handleEditKey(key)
	}

	action := state.keys.Resolve("settings", key.String())
	switch action {
	case "up", "k":
		state.move(-1)
	case "down", "j":
		state.move(1)
	case "home", "g":
		state.cursor = 0
	case "end", "G":
		state.cursor = maxInt(0, len(state.entries())-1)
	case "[", "previous_group":
		state.jumpGroup(-1)
	case "]", "next_group":
		state.jumpGroup(1)
	case "/", "filter":
		return s.openFilter()
	}

	entry, ok := state.focusedEntry()
	if !ok {
		return s.syncPreview()
	}
	group := settingGroups[entry.groupIndex]
	if entry.header() {
		switch action {
		case "enter", " ":
			state.toggleGroup(entry.groupIndex)
		}
	}
	switch action {
	case "s":
		return s, s.saveForm()
	case "r":
		state.form = config.Defaults()
		// Keybindings are edited in the file, not in this form. Keep the
		// loaded overrides so saving defaults does not erase them.
		state.form.Keys = state.original.Keys
		state.dropError()
		state.status = "Defaults loaded. Press s to save them."
	case "esc":
		if state.filter != "" {
			state.clearFilter()
			state.status = "Filter cleared."
			return s, nil
		}
		state.form = state.original
		state.confirmEditor = false
		state.dropError()
		state.status = "Reverted to the last saved configuration."
	case "E":
		return s.requestExternalEditor()
	}
	if entry.header() {
		return s.syncPreview()
	}
	field := group.Fields[entry.fieldIndex]
	switch action {
	case "enter":
		switch field.Kind {
		case settingBool:
			state.toggle(field)
		case settingChoice:
			if field.Key == "theme" {
				return s.openThemePicker()
			}
			state.adjust(field, 1)
		case settingReadOnly:
			if field.Key == "keymap" {
				return s.requestExternalEditor()
			}
			state.status = state.keyHint()
		default:
			state.startEdit(field)
		}
	case " ":
		switch field.Kind {
		case settingBool:
			state.toggle(field)
		case settingReadOnly:
			state.status = state.keyHint()
		default:
			state.status = field.Label + " is changed with enter or left/right."
		}
	case "left":
		state.adjust(field, -1)
	case "right":
		state.adjust(field, 1)
	}
	return s.syncPreview()
}

// openFilter opens the live filter prompt prefilled with the active query.
func (s SettingsScreen) openFilter() (Screen, tea.Cmd) {
	state := s.state
	state.filtering = true
	state.filterDraft = state.filter
	state.status = "Type to filter settings. enter keeps the filter, esc clears it."
	return s, nil
}

// handleFilterKey edits the live query. The visible entries follow every
// keystroke; enter commits the filter, and esc clears it.
func (s SettingsScreen) handleFilterKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	state := s.state
	switch key.String() {
	case "esc":
		state.clearFilter()
		state.status = "Filter cleared."
		return s, nil
	case "enter":
		state.filtering = false
		state.filter = strings.TrimSpace(state.filterDraft)
		state.filterDraft = state.filter
		state.cursor = 0
		state.offset = 0
		if state.filter == "" {
			state.status = "Filter cleared."
		} else {
			state.status = fmt.Sprintf("Filter %q: %d setting(s). esc clears it.", state.filter, state.fieldCount())
		}
		return s, nil
	case "backspace":
		if state.filterDraft != "" {
			runes := []rune(state.filterDraft)
			state.filterDraft = string(runes[:len(runes)-1])
		}
	case "ctrl+u":
		state.filterDraft = ""
	default:
		switch key.Type {
		case tea.KeyRunes:
			state.filterDraft += string(key.Runes)
		case tea.KeySpace:
			state.filterDraft += " "
		}
	}
	state.cursor = 0
	state.offset = 0
	return s, nil
}

// clearFilter closes the prompt and drops the active query.
func (s *settingsState) clearFilter() {
	s.filtering = false
	s.filter = ""
	s.filterDraft = ""
	s.cursor = 0
	s.offset = 0
}

func (s SettingsScreen) openThemePicker() (Screen, tea.Cmd) {
	state := s.state
	if len(state.themes) == 0 {
		state.status = "No themes are available."
		return s, nil
	}
	cursor := 0
	for index, name := range state.themes {
		if name == state.form.Theme {
			cursor = index
			break
		}
	}
	state.themePicker = &themePicker{original: state.previewed, cursor: cursor}
	return s, nil
}

func (s SettingsScreen) handleThemePickerKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	state := s.state
	picker := state.themePicker
	total := len(state.themes)
	switch key.String() {
	case "esc":
		original := picker.original
		state.themePicker = nil
		state.status = "Theme preview cancelled."
		if state.previewed != original {
			state.previewed = original
			return s, previewTheme(original)
		}
		return s, nil
	case "enter":
		if total == 0 {
			state.themePicker = nil
			return s, nil
		}
		chosen := state.themes[picker.cursor]
		state.form.Theme = chosen
		state.themePicker = nil
		state.status = fmt.Sprintf("Theme set to %s. Press s to save.", chosen)
		return s.syncPreview()
	case "up", "k":
		picker.cursor--
	case "down", "j":
		picker.cursor++
	case "home", "g":
		picker.cursor = 0
	case "end", "G":
		picker.cursor = total - 1
	case "pgup":
		picker.cursor -= 8
	case "pgdown":
		picker.cursor += 8
	default:
		return s, nil
	}
	if picker.cursor < 0 {
		picker.cursor = 0
	}
	if picker.cursor >= total {
		picker.cursor = maxInt(0, total-1)
	}
	chosen := state.themes[picker.cursor]
	if state.previewed == chosen {
		return s, nil
	}
	state.previewed = chosen
	return s, previewTheme(chosen)
}

// syncPreview emits a palette change when the form theme differs from the one
// currently applied by the router.
func (s SettingsScreen) syncPreview() (Screen, tea.Cmd) {
	state := s.state
	if state.form.Theme == state.previewed {
		return s, nil
	}
	state.previewed = state.form.Theme
	return s, previewTheme(state.form.Theme)
}

func (s SettingsScreen) handleEditKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	state := s.state
	field, ok := state.focused()
	if !ok {
		state.editing = false
		return s, nil
	}
	switch key.String() {
	case "esc":
		state.editing = false
		state.input = ""
		state.status = "Edit cancelled."
		return s, nil
	case "enter":
		if err := state.commitEdit(field); err != nil {
			state.err = err
			state.status = err.Error()
			return s, nil
		}
		state.editing = false
		state.input = ""
		state.dropError()
		state.status = field.Label + " updated. Press s to save."
		return s.syncPreview()
	case "backspace":
		if state.input != "" {
			runes := []rune(state.input)
			state.input = string(runes[:len(runes)-1])
		}
	case "ctrl+u":
		state.input = ""
	default:
		switch key.Type {
		case tea.KeyRunes:
			state.input += string(key.Runes)
		case tea.KeySpace:
			state.input += " "
		}
	}
	return s, nil
}

// requestExternalEditor opens the configuration file in $VISUAL or $EDITOR.
// The form is saved first when it holds unsaved edits, so a later save cannot
// overwrite the external changes. A second press confirms the overwrite.
func (s SettingsScreen) requestExternalEditor() (Screen, tea.Cmd) {
	state := s.state
	if strings.TrimSpace(state.path) == "" {
		state.status = "This session has no configuration file to edit."
		return s, nil
	}
	resolve := state.editor
	if resolve == nil {
		resolve = editorCommand
	}
	name, arguments, ok := resolve()
	if !ok {
		state.err = fmt.Errorf("no editor")
		state.status = "Set $VISUAL or $EDITOR to choose an editor."
		return s, nil
	}

	var saveCmd tea.Cmd
	if !reflect.DeepEqual(state.form, state.original) {
		if !state.confirmEditor {
			state.confirmEditor = true
			state.status = "The form has unsaved edits. " + name + " opens the config file and a later save overwrites it. Press " +
				s.editKey() + " again to save and open the file, or s to save first."
			return s, nil
		}
		saveCmd = s.saveForm()
		if state.err != nil {
			state.confirmEditor = false
			return s, saveCmd
		}
	}
	state.confirmEditor = false
	state.dropError()

	target := state.path
	if _, err := os.Stat(target); err != nil {
		form := state.form
		if form.Validate() != nil || state.save == nil {
			form = config.Defaults()
		}
		if err := s.writeConfig(form); err != nil {
			state.err = err
			state.status = "Could not create " + target + ": " + err.Error()
			return s, nil
		}
	}

	command := exec.Command(name, append(arguments, target)...)
	state.status = "Opened " + target + " in " + name + "."
	editorCmd := tea.ExecProcess(command, func(err error) tea.Msg {
		return SettingsEditorDone{Err: err}
	})
	if saveCmd != nil {
		return s, tea.Batch(saveCmd, editorCmd)
	}
	return s, editorCmd
}

// writeConfig writes one configuration through the save hook.
func (s SettingsScreen) writeConfig(form config.Config) error {
	if s.state.save == nil {
		return fmt.Errorf("no config writer")
	}
	return s.state.save(form)
}

// editKey is the configured key that opens the file, for status messages.
func (s SettingsScreen) editKey() string {
	keys := s.state.keys.Keys("settings", "edit_file")
	if len(keys) == 0 {
		return "E"
	}
	return keys[0]
}

// handleEditorDone reloads the file after the editor exits.
func (s SettingsScreen) handleEditorDone(event SettingsEditorDone) (Screen, tea.Cmd) {
	state := s.state
	if event.Err != nil {
		state.err = fmt.Errorf("editor failed: %w", event.Err)
		state.status = "Editor failed for " + state.path + ": " + event.Err.Error()
		return s, nil
	}
	if state.load == nil {
		state.status = "Closed the editor for " + state.path + "."
		return s, nil
	}
	reloaded, err := state.load()
	if err != nil {
		state.err = fmt.Errorf("invalid config: %w", err)
		state.status = "Kept the running config. " + state.path + " was not applied: " + err.Error()
		return s, nil
	}
	state.original = reloaded
	state.form = reloaded
	state.previewed = reloaded.Theme
	state.dropError()
	state.refreshKeys(reloaded)
	state.status = "Reloaded " + state.path + "."
	return s, func() tea.Msg {
		return SettingsReloaded{Config: reloaded, Keys: state.keys}
	}
}

// adoptReloaded takes the values the router applied after a reload.
func (s SettingsScreen) adoptReloaded(event SettingsReloaded) {
	state := s.state
	state.original = event.Config
	state.form = event.Config
	state.previewed = event.Config.Theme
	state.keys = event.Keys
}

// refreshKeys rebuilds the keymap from the reloaded configuration. An invalid
// keymap keeps the running one so the TUI stays usable.
func (s *settingsState) refreshKeys(cfg config.Config) {
	built, err := keymap.Build(cfg.Keys)
	if err != nil {
		s.err = err
		return
	}
	s.keys = built
}

func (s SettingsScreen) saveForm() tea.Cmd {
	state := s.state
	form := state.form
	if err := form.Validate(); err != nil {
		state.err = err
		state.status = "Fix the configuration errors before saving: " + err.Error()
		return nil
	}
	if state.save == nil {
		state.err = fmt.Errorf("no config writer")
		state.status = "This session cannot save the configuration."
		return nil
	}
	if err := state.save(form); err != nil {
		state.err = err
		state.status = "Could not save the configuration: " + err.Error()
		return nil
	}
	state.original = form
	state.err = nil
	state.status = "Saved to " + state.path + "."
	state.refreshKeys(form)
	return func() tea.Msg { return SettingsSaved{Config: form, Keys: state.keys} }
}

// focused returns the field under the cursor. It reports false when the cursor
// rests on a group header.
func (s *settingsState) focused() (settingField, bool) {
	entry, ok := s.focusedEntry()
	if !ok || entry.header() {
		return settingField{}, false
	}
	return settingGroups[entry.groupIndex].Fields[entry.fieldIndex], true
}

func (s *settingsState) focusedEntry() (settingEntry, bool) {
	entries := s.entries()
	if len(entries) == 0 {
		s.cursor = 0
		return settingEntry{}, false
	}
	if s.cursor < 0 {
		s.cursor = 0
	}
	if s.cursor >= len(entries) {
		s.cursor = len(entries) - 1
	}
	return entries[s.cursor], true
}

func (s *settingsState) move(delta int) {
	total := len(s.entries())
	if total == 0 {
		s.cursor = 0
		return
	}
	s.cursor = clampInt(s.cursor+delta, 0, total-1)
}

// jumpGroup moves the cursor to the next or previous visible group header.
func (s *settingsState) jumpGroup(delta int) {
	entries := s.entries()
	if len(entries) == 0 {
		return
	}
	current, ok := s.focusedEntry()
	if !ok {
		return
	}
	if delta < 0 {
		for index := len(entries) - 1; index >= 0; index-- {
			entry := entries[index]
			if entry.header() && entry.groupIndex < current.groupIndex {
				s.cursor = index
				return
			}
		}
		return
	}
	for index, entry := range entries {
		if entry.header() && entry.groupIndex > current.groupIndex {
			s.cursor = index
			return
		}
	}
}

// toggleGroup folds or unfolds one section. The cursor stays on its header.
func (s *settingsState) toggleGroup(groupIndex int) {
	if groupIndex < 0 || groupIndex >= len(settingGroups) {
		return
	}
	group := settingGroups[groupIndex]
	s.collapsed[group.Key] = !s.collapsed[group.Key]
}

// query returns the live query while the prompt is open, else the committed
// filter.
func (s *settingsState) query() string {
	if s.filtering {
		return s.filterDraft
	}
	return s.filter
}

// entries builds the visible rows: every group header plus its visible fields.
// A non-empty query ignores the collapse state so matches stay reachable.
func (s *settingsState) entries() []settingEntry {
	query := strings.ToLower(strings.TrimSpace(s.query()))
	entries := make([]settingEntry, 0, len(settingFields)+len(settingGroups))
	for groupIndex := range settingGroups {
		group := &settingGroups[groupIndex]
		groupHit := query != "" && fuzzySettingMatch(group.Title, query)
		matches := make([]int, 0, len(group.Fields))
		for fieldIndex := range group.Fields {
			if query == "" || groupHit || s.fieldMatches(group.Fields[fieldIndex], group.Title, query) {
				matches = append(matches, fieldIndex)
			}
		}
		if query != "" && len(matches) == 0 {
			continue
		}
		entries = append(entries, settingEntry{groupIndex: groupIndex, fieldIndex: -1})
		if query == "" && s.collapsed[group.Key] {
			continue
		}
		for _, fieldIndex := range matches {
			entries = append(entries, settingEntry{groupIndex: groupIndex, fieldIndex: fieldIndex})
		}
	}
	return entries
}

// fieldCount counts the visible fields, excluding group headers.
func (s *settingsState) fieldCount() int {
	count := 0
	for _, entry := range s.entries() {
		if !entry.header() {
			count++
		}
	}
	return count
}

// fieldMatches checks the label, key, hint, group name, and current value.
func (s *settingsState) fieldMatches(field settingField, groupTitle, query string) bool {
	values := []string{field.Label, field.Key, field.Hint, groupTitle, s.display(field)}
	for _, value := range values {
		if fuzzySettingMatch(value, query) {
			return true
		}
	}
	return false
}

// fuzzySettingMatch accepts a substring or a subsequence, so "pvwd" finds
// "Preview width" without spacing the query exactly.
func fuzzySettingMatch(text, query string) bool {
	text = strings.ToLower(text)
	if strings.Contains(text, query) {
		return true
	}
	runes := []rune(query)
	if len(runes) == 0 {
		return true
	}
	position := 0
	for _, char := range text {
		if char != runes[position] {
			continue
		}
		position++
		if position == len(runes) {
			return true
		}
	}
	return false
}

func (s *settingsState) dropError() {
	s.err = nil
}

func (s *settingsState) toggle(field settingField) {
	switch field.Key {
	case "ui.show_hidden":
		s.form.UI.ShowHidden = !s.form.UI.ShowHidden
	case "ui.nerd_fonts":
		s.form.UI.NerdFonts = !s.form.UI.NerdFonts
	case "ui.mouse":
		s.form.UI.Mouse = !s.form.UI.Mouse
	case "ui.preview_enabled":
		s.form.UI.PreviewEnabled = !s.form.UI.PreviewEnabled
	case "ui.preview_word_wrap":
		s.form.UI.PreviewWordWrap = !s.form.UI.PreviewWordWrap
	case "ui.preview_line_numbers":
		s.form.UI.PreviewLineNumbers = !s.form.UI.PreviewLineNumbers
	case "ui.preview_syntax":
		s.form.UI.PreviewSyntax = !s.form.UI.PreviewSyntax
	case "duplicates.media_fuzzy":
		s.form.Duplicates.MediaFuzzy = !s.form.Duplicates.MediaFuzzy
	case "duplicates.cross_extension":
		s.form.Duplicates.CrossExtension = !s.form.Duplicates.CrossExtension
	case "temp.use_builtin_patterns":
		s.form.Temp.UseBuiltinPatterns = !s.form.Temp.UseBuiltinPatterns
	case "delete.use_trash":
		s.form.Delete.UseTrash = !s.form.Delete.UseTrash
	default:
		return
	}
	s.dropError()
	s.status = field.Label + " updated. Press s to save."
}

func (s *settingsState) adjust(field settingField, delta int) {
	switch field.Key {
	case "start_screen":
		s.form.StartScreen = cycleChoice(s.form.StartScreen, s.screens, delta)
	case "duplicates.strategy":
		s.form.Duplicates.Strategy = config.Strategy(cycleChoice(
			string(s.form.Duplicates.Strategy), duplicateStrategyChoices, delta))
	case "duplicates.scope":
		s.form.Duplicates.Scope = cycleChoice(s.form.Duplicates.Scope, duplicateScopeChoices, delta)
	case "ui.preview_width":
		width := s.form.UI.PreviewWidth
		if width == 0 {
			width = config.DefaultPreviewWidth
		}
		s.form.UI.PreviewWidth = clampInt(width+delta*5, config.MinPreviewWidth, config.MaxPreviewWidth)
	case "ui.preview_max_bytes":
		cap := s.form.UI.PreviewMaxBytes
		if cap == 0 {
			cap = config.DefaultPreviewMaxBytes
		}
		s.form.UI.PreviewMaxBytes = clampInt64(cap+int64(delta)*64*1024, 0, config.MaxPreviewBytes)
	case "analysis.max_depth":
		s.form.Analysis.MaxDepth = clampInt(s.form.Analysis.MaxDepth+delta, 0, 1024)
	case "analysis.workers":
		s.form.Analysis.Workers = clampInt(s.form.Analysis.Workers+delta, 0, 256)
	case "analysis.overview_top":
		s.form.Analysis.OverviewTop = clampInt(s.form.Analysis.OverviewTop+delta, 0, 100)
	case "duplicates.sample_bytes":
		s.form.Duplicates.SampleBytes = clampInt64(s.form.Duplicates.SampleBytes+int64(delta)*1024, 0, 1<<30)
	case "duplicates.min_size":
		s.form.Duplicates.MinSize = clampInt64(s.form.Duplicates.MinSize+int64(delta)*1024, 0, 1<<40)
	case "duplicates.fuzzy_threshold":
		s.form.Duplicates.FuzzyThreshold = clampFloat(s.form.Duplicates.FuzzyThreshold+float64(delta)*0.05, 0, 1)
	case "terminal.mode":
		s.form.Terminal.Mode = cycleChoice(s.form.Terminal.Mode, terminalModeChoices, delta)
	case "terminal.scrollback":
		s.form.Terminal.Scrollback = clampInt(s.form.Terminal.Scrollback+delta, 0, 100000)
	default:
		if field.Kind == settingReadOnly {
			s.status = s.keyHint()
			return
		}
		s.status = field.Label + " is edited with enter."
		return
	}
	s.dropError()
	s.status = field.Label + " updated. Press s to save."
}

func (s *settingsState) startEdit(field settingField) {
	s.editing = true
	s.input = s.editSeed(field)
	s.status = "Editing " + strings.ToLower(field.Label) + ". Enter applies, esc cancels."
}

func (s *settingsState) editSeed(field settingField) string {
	switch field.Key {
	case "analysis.max_depth":
		return strconv.Itoa(s.form.Analysis.MaxDepth)
	case "analysis.workers":
		return strconv.Itoa(s.form.Analysis.Workers)
	case "analysis.overview_top":
		return strconv.Itoa(s.form.Analysis.OverviewTop)
	case "duplicates.sample_bytes":
		return strconv.FormatInt(s.form.Duplicates.SampleBytes, 10)
	case "duplicates.min_size":
		return strconv.FormatInt(s.form.Duplicates.MinSize, 10)
	case "duplicates.fuzzy_threshold":
		return strconv.FormatFloat(s.form.Duplicates.FuzzyThreshold, 'f', 2, 64)
	case "duplicates.media_tokens":
		return strings.Join(s.form.Duplicates.MediaTokens, ", ")
	case "temp.patterns":
		return strings.Join(s.form.Temp.Patterns, ", ")
	case "terminal.shell":
		return s.form.Terminal.Shell
	case "terminal.scrollback":
		return strconv.Itoa(s.form.Terminal.Scrollback)
	case "ui.theme_dir":
		return s.form.UI.ThemeDir
	case "ui.preview_width":
		return strconv.Itoa(s.form.UI.PreviewWidth)
	case "ui.preview_max_bytes":
		return strconv.FormatInt(s.form.UI.PreviewMaxBytes, 10)
	}
	return ""
}

func (s *settingsState) commitEdit(field settingField) error {
	value := strings.TrimSpace(s.input)
	switch field.Key {
	case "analysis.max_depth":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return fmt.Errorf("scan depth must be zero or a positive number")
		}
		s.form.Analysis.MaxDepth = parsed
	case "analysis.workers":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return fmt.Errorf("scan workers must be zero or a positive number")
		}
		s.form.Analysis.Workers = parsed
	case "analysis.overview_top":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return fmt.Errorf("overview rows must be zero or a positive number")
		}
		s.form.Analysis.OverviewTop = parsed
	case "duplicates.sample_bytes":
		parsed, err := parseSizeInput(value)
		if err != nil {
			return err
		}
		s.form.Duplicates.SampleBytes = parsed
	case "duplicates.min_size":
		parsed, err := parseSizeInput(value)
		if err != nil {
			return err
		}
		s.form.Duplicates.MinSize = parsed
	case "duplicates.fuzzy_threshold":
		parsed, err := strconv.ParseFloat(value, 64)
		if err != nil || parsed < 0 || parsed > 1 {
			return fmt.Errorf("fuzzy threshold must be between 0 and 1")
		}
		s.form.Duplicates.FuzzyThreshold = parsed
	case "duplicates.media_tokens":
		s.form.Duplicates.MediaTokens = splitList(value)
	case "temp.patterns":
		s.form.Temp.Patterns = splitList(value)
	case "terminal.shell":
		s.form.Terminal.Shell = value
	case "terminal.scrollback":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < 0 {
			return fmt.Errorf("terminal scrollback must be zero or a positive number")
		}
		s.form.Terminal.Scrollback = parsed
	case "ui.theme_dir":
		s.form.UI.ThemeDir = value
	case "ui.preview_width":
		parsed, err := strconv.Atoi(value)
		if err != nil || parsed < config.MinPreviewWidth || parsed > config.MaxPreviewWidth {
			return fmt.Errorf("preview width must be between %d and %d", config.MinPreviewWidth, config.MaxPreviewWidth)
		}
		s.form.UI.PreviewWidth = parsed
	case "ui.preview_max_bytes":
		parsed, err := parseSizeInput(value)
		if err != nil {
			return err
		}
		if parsed < 0 || parsed > config.MaxPreviewBytes {
			return fmt.Errorf("preview byte cap must be between 0 and %d", config.MaxPreviewBytes)
		}
		s.form.UI.PreviewMaxBytes = parsed
	default:
		return fmt.Errorf("%s is changed with left/right or space", field.Label)
	}
	return nil
}

func splitList(value string) []string {
	parts := strings.Split(value, ",")
	items := make([]string, 0, len(parts))
	for _, part := range parts {
		trimmed := strings.TrimSpace(part)
		if trimmed != "" {
			items = append(items, trimmed)
		}
	}
	return items
}

func cycleChoice(current string, choices []string, delta int) string {
	if len(choices) == 0 {
		return current
	}
	index := -1
	for i, choice := range choices {
		if choice == current {
			index = i
			break
		}
	}
	if index < 0 {
		if delta < 0 {
			return choices[len(choices)-1]
		}
		return choices[0]
	}
	index = (index + delta + len(choices)) % len(choices)
	return choices[index]
}

func clampInt(value, low, high int) int {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampInt64(value, low, high int64) int64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func clampFloat(value, low, high float64) float64 {
	if value < low {
		return low
	}
	if value > high {
		return high
	}
	return value
}

func (s *settingsState) display(field settingField) string {
	switch field.Key {
	case "theme":
		return s.form.Theme
	case "start_screen":
		return s.form.StartScreen
	case "ui.show_hidden":
		return onOff(s.form.UI.ShowHidden)
	case "ui.nerd_fonts":
		return onOff(s.form.UI.NerdFonts)
	case "ui.mouse":
		return onOff(s.form.UI.Mouse)
	case "ui.theme_dir":
		if s.form.UI.ThemeDir == "" {
			return "(user config dir)/themes"
		}
		return s.form.UI.ThemeDir
	case "ui.preview_enabled":
		return onOff(s.form.UI.PreviewEnabled)
	case "ui.preview_width":
		if s.form.UI.PreviewWidth == 0 {
			return fmt.Sprintf("default (%d%%)", config.DefaultPreviewWidth)
		}
		return fmt.Sprintf("%d%%", s.form.UI.PreviewWidth)
	case "ui.preview_word_wrap":
		return onOff(s.form.UI.PreviewWordWrap)
	case "ui.preview_line_numbers":
		return onOff(s.form.UI.PreviewLineNumbers)
	case "ui.preview_syntax":
		return onOff(s.form.UI.PreviewSyntax)
	case "ui.preview_max_bytes":
		if s.form.UI.PreviewMaxBytes == 0 {
			return fmt.Sprintf("default (%s)", humanBytes(config.DefaultPreviewMaxBytes))
		}
		return fmt.Sprintf("%s (%d bytes)", humanBytes(s.form.UI.PreviewMaxBytes), s.form.UI.PreviewMaxBytes)
	case "analysis.max_depth":
		if s.form.Analysis.MaxDepth == 0 {
			return "unlimited"
		}
		return strconv.Itoa(s.form.Analysis.MaxDepth)
	case "analysis.workers":
		if s.form.Analysis.Workers == 0 {
			return "auto"
		}
		return strconv.Itoa(s.form.Analysis.Workers)
	case "analysis.overview_top":
		if s.form.Analysis.OverviewTop == 0 {
			return "auto (10)"
		}
		return strconv.Itoa(s.form.Analysis.OverviewTop)
	case "duplicates.strategy":
		return string(s.form.Duplicates.Strategy)
	case "duplicates.rules":
		if label := configRulesLabel(s.form.Duplicates.Rules); label != "" {
			return label
		}
		return "strategy: " + string(s.form.Duplicates.Strategy)
	case "duplicates.scope":
		if s.form.Duplicates.Scope == "" {
			return "files"
		}
		return s.form.Duplicates.Scope
	case "duplicates.sample_bytes":
		return fmt.Sprintf("%s (%d bytes)", humanBytes(s.form.Duplicates.SampleBytes), s.form.Duplicates.SampleBytes)
	case "duplicates.min_size":
		return fmt.Sprintf("%s (%d bytes)", humanBytes(s.form.Duplicates.MinSize), s.form.Duplicates.MinSize)
	case "duplicates.media_fuzzy":
		return onOff(s.form.Duplicates.MediaFuzzy)
	case "duplicates.fuzzy_threshold":
		return strconv.FormatFloat(s.form.Duplicates.FuzzyThreshold, 'f', 2, 64)
	case "duplicates.cross_extension":
		return onOff(s.form.Duplicates.CrossExtension)
	case "duplicates.media_tokens":
		return listLabel(s.form.Duplicates.MediaTokens)
	case "temp.use_builtin_patterns":
		return onOff(s.form.Temp.UseBuiltinPatterns)
	case "temp.patterns":
		return listLabel(s.form.Temp.Patterns)
	case "terminal.shell":
		if s.form.Terminal.Shell == "" {
			return "platform default"
		}
		return s.form.Terminal.Shell
	case "terminal.mode":
		if s.form.Terminal.Mode == "" {
			return config.DefaultTerminalMode
		}
		return s.form.Terminal.Mode
	case "terminal.scrollback":
		if s.form.Terminal.Scrollback == 0 {
			return fmt.Sprintf("default (%d)", config.DefaultTerminalScrollback)
		}
		return strconv.Itoa(s.form.Terminal.Scrollback)
	case "delete.use_trash":
		return onOff(s.form.Delete.UseTrash)
	case "keymap":
		if s.keys.Overrides() == 0 {
			return "built-in defaults"
		}
		return fmt.Sprintf("%d action(s) overridden", s.keys.Overrides())
	}
	return ""
}

// settingChanged reports whether one form value differs from the saved
// configuration. Read-only rows never count as unsaved.
func settingChanged(key string, current, original config.Config) bool {
	switch key {
	case "theme":
		return current.Theme != original.Theme
	case "start_screen":
		return current.StartScreen != original.StartScreen
	case "ui.theme_dir":
		return current.UI.ThemeDir != original.UI.ThemeDir
	case "ui.nerd_fonts":
		return current.UI.NerdFonts != original.UI.NerdFonts
	case "ui.mouse":
		return current.UI.Mouse != original.UI.Mouse
	case "ui.show_hidden":
		return current.UI.ShowHidden != original.UI.ShowHidden
	case "ui.preview_enabled":
		return current.UI.PreviewEnabled != original.UI.PreviewEnabled
	case "ui.preview_width":
		return current.UI.PreviewWidth != original.UI.PreviewWidth
	case "ui.preview_word_wrap":
		return current.UI.PreviewWordWrap != original.UI.PreviewWordWrap
	case "ui.preview_line_numbers":
		return current.UI.PreviewLineNumbers != original.UI.PreviewLineNumbers
	case "ui.preview_syntax":
		return current.UI.PreviewSyntax != original.UI.PreviewSyntax
	case "ui.preview_max_bytes":
		return current.UI.PreviewMaxBytes != original.UI.PreviewMaxBytes
	case "analysis.max_depth":
		return current.Analysis.MaxDepth != original.Analysis.MaxDepth
	case "analysis.workers":
		return current.Analysis.Workers != original.Analysis.Workers
	case "analysis.overview_top":
		return current.Analysis.OverviewTop != original.Analysis.OverviewTop
	case "duplicates.strategy":
		return current.Duplicates.Strategy != original.Duplicates.Strategy
	case "duplicates.rules":
		return !reflect.DeepEqual(current.Duplicates.Rules, original.Duplicates.Rules)
	case "duplicates.scope":
		return current.Duplicates.Scope != original.Duplicates.Scope
	case "duplicates.sample_bytes":
		return current.Duplicates.SampleBytes != original.Duplicates.SampleBytes
	case "duplicates.min_size":
		return current.Duplicates.MinSize != original.Duplicates.MinSize
	case "duplicates.media_fuzzy":
		return current.Duplicates.MediaFuzzy != original.Duplicates.MediaFuzzy
	case "duplicates.fuzzy_threshold":
		return current.Duplicates.FuzzyThreshold != original.Duplicates.FuzzyThreshold
	case "duplicates.cross_extension":
		return current.Duplicates.CrossExtension != original.Duplicates.CrossExtension
	case "duplicates.media_tokens":
		return !reflect.DeepEqual(current.Duplicates.MediaTokens, original.Duplicates.MediaTokens)
	case "temp.use_builtin_patterns":
		return current.Temp.UseBuiltinPatterns != original.Temp.UseBuiltinPatterns
	case "temp.patterns":
		return !reflect.DeepEqual(current.Temp.Patterns, original.Temp.Patterns)
	case "terminal.shell":
		return current.Terminal.Shell != original.Terminal.Shell
	case "terminal.mode":
		return current.Terminal.Mode != original.Terminal.Mode
	case "terminal.scrollback":
		return current.Terminal.Scrollback != original.Terminal.Scrollback
	case "delete.use_trash":
		return current.Delete.UseTrash != original.Delete.UseTrash
	}
	return false
}

func (s *settingsState) changed(field settingField) bool {
	return settingChanged(field.Key, s.form, s.original)
}

func (s *settingsState) changedCount() int {
	count := 0
	for _, field := range settingFields {
		if s.changed(field) {
			count++
		}
	}
	return count
}

// keyHint explains where the keymap is edited.
func (s *settingsState) keyHint() string {
	path := s.path
	if strings.TrimSpace(path) == "" {
		path = "the configuration file"
	}
	return "Read-only. Edit the [keys] tables in " + path + " and restart."
}

// configRulesLabel renders persisted rule groups as AND/OR clusters.
func configRulesLabel(groups []config.RuleGroup) string {
	parts := make([]string, 0, len(groups))
	for _, group := range groups {
		clauses := make([]string, 0, len(group.Clauses))
		for _, clause := range group.Clauses {
			clauses = append(clauses, clause.Type)
		}
		if len(clauses) == 0 {
			continue
		}
		parts = append(parts, strings.Join(clauses, " AND "))
	}
	return strings.Join(parts, " OR ")
}

func listLabel(items []string) string {
	if len(items) == 0 {
		return "(none)"
	}
	return strings.Join(items, ", ")
}

// rowsTop is the first row below the fixed header lines. It matches the order
// the View method appends title, config path, status, preview swatch, a blank,
// and the optional filter line.
func (s *settingsState) rowsTop() int {
	top := 5
	if s.filtering || s.filter != "" {
		top++
	}
	return top
}

// footerLineCount is the number of lines drawn below the rows: the blank
// separator, the hint, the key footer, and the optional config path.
func (s *settingsState) footerLineCount() int {
	count := 3
	if strings.TrimSpace(s.path) != "" {
		count++
	}
	return count
}

// pinnedGroup reports the current group header when it scrolled above the
// first visible row, so the view can keep it on screen.
func (s *settingsState) pinnedGroup(entries []settingEntry) (settingEntry, bool) {
	if s.offset <= 0 {
		return settingEntry{}, false
	}
	current, ok := s.focusedEntry()
	if !ok {
		return settingEntry{}, false
	}
	for index, entry := range entries {
		if entry.header() && entry.groupIndex == current.groupIndex {
			return entry, index < s.offset
		}
	}
	return settingEntry{}, false
}

// layout returns the visible entries and the row window. The pinned header
// consumes one row when the current section scrolled away.
func (s *settingsState) layout(height int) (entries []settingEntry, top, visible int, pinned bool) {
	entries = s.entries()
	top = s.rowsTop()
	visible = maxInt(1, height-top-s.footerLineCount())
	_, pinned = s.pinnedGroup(entries)
	if pinned {
		top++
		visible = maxInt(1, visible-1)
	}
	return entries, top, visible, pinned
}

// View implements Screen.
func (s SettingsScreen) View(styles theme.Styles, width, height int) string {
	width = clampWidth(width)
	state := s.state

	lines := []string{
		styles.Title.Render("Settings"),
		styles.Muted.Render(truncatePlain("Config: "+state.path, width)),
	}
	statusStyle := styles.Body
	if state.err != nil {
		statusStyle = styles.Error
	}
	status := state.status
	if status == "" {
		status = "Edit values, then press s to validate and save."
	}
	lines = append(lines, statusStyle.Render(truncatePlain(status, width)))
	swatch := styles.Accent.Render("██") + styles.Success.Render("██") +
		styles.Error.Render("██") + styles.Warning.Render("██")
	lines = append(lines, styles.Muted.Render("Preview: ")+swatch+" "+
		styles.Body.Render(styles.Palette.Name), "")
	if state.filtering || state.filter != "" {
		count := state.fieldCount()
		if state.filtering {
			query := state.filterDraft + "_"
			lines = append(lines, styles.Accent.Render("Filter: ")+
				styles.Body.Render(truncatePlain(query, maxInt(4, width-20)))+
				styles.Muted.Render(fmt.Sprintf("  %d match(es)", count)))
		} else {
			lines = append(lines, styles.Muted.Render(truncatePlain(
				fmt.Sprintf("Filter: %s  (%d matches)  esc clears", state.filter, count), width)))
		}
	}

	_, _, available, _ := state.layout(height)
	state.ensureVisible(available)
	entries, _, available, pinned := state.layout(height)
	state.ensureVisible(available)
	if pinned {
		if entry, ok := state.pinnedGroup(entries); ok {
			group := settingGroups[entry.groupIndex]
			lines = append(lines, styles.Accent.Render("▾ ")+styles.Body.Render(group.Title)+
				styles.Muted.Render("  pinned"))
		}
	}

	labelWidth := 20
	if width < 45 {
		labelWidth = 12
	} else if width < 60 {
		labelWidth = 16
	}
	end := state.offset + available
	if end > len(entries) {
		end = len(entries)
	}
	if len(entries) == 0 {
		lines = append(lines, styles.Muted.Render(truncatePlain(
			fmt.Sprintf("No settings match %q.", strings.TrimSpace(state.query())), width)))
	}
	for index := state.offset; index < end; index++ {
		entry := entries[index]
		focused := index == state.cursor
		prefix := "  "
		if focused {
			prefix = styles.Accent.Render("› ")
		}
		group := settingGroups[entry.groupIndex]
		if entry.header() {
			arrow := "▾ "
			if state.query() == "" && state.collapsed[group.Key] {
				arrow = "▸ "
			}
			label := fmt.Sprintf("%s%s (%d)", arrow, group.Title, len(group.Fields))
			labelStyle := styles.Body
			if focused {
				labelStyle = styles.Accent
			}
			rendered := prefix + labelStyle.Render(truncatePlain(
				label, maxInt(4, width-2)))
			if index == state.hover && !focused {
				rendered = styles.Hover(rendered, width)
			}
			lines = append(lines, rendered)
			continue
		}
		field := group.Fields[entry.fieldIndex]
		labelStyle := styles.Body
		valueStyle := styles.Muted
		if focused {
			labelStyle = styles.Accent
			valueStyle = styles.Body
		}
		value := state.display(field)
		if focused && state.editing {
			value = state.input + "_"
		}
		if field.Kind == settingBool {
			if value == "on" {
				valueStyle = styles.Success
			} else {
				valueStyle = styles.Muted
			}
		}
		marker := "  "
		if state.changed(field) {
			marker = styles.Warning.Render("• ")
		}
		label := fmt.Sprintf("%-*s", labelWidth, truncatePlain(field.Label, labelWidth))
		valueWidth := maxInt(4, width-2-2-labelWidth-2)
		rendered := prefix + marker + labelStyle.Render(label) + "  " +
			valueStyle.Render(truncatePlain(value, valueWidth))
		if index == state.hover && !focused {
			rendered = styles.Hover(rendered, width)
		}
		lines = append(lines, rendered)
	}

	hint := "Select a setting to see what it changes."
	if entry, ok := state.focusedEntry(); ok {
		if entry.header() {
			hint = "enter or space folds the section; [ and ] jump between sections."
		} else {
			field := settingGroups[entry.groupIndex].Fields[entry.fieldIndex]
			hint = field.Hint
			if field.Key == "keymap" {
				hint = state.keyHint()
			}
		}
	}
	changed := state.changedCount()
	bar, _ := renderActionBar(styles, settingsActions(changed), width, "")
	lines = append(lines, "", styles.Muted.Render(truncatePlain(hint, width)), bar)
	if path := strings.TrimSpace(state.path); path != "" {
		lines = append(lines, styles.Muted.Render(truncatePlain(
			"config: "+path+"  ("+s.editKey()+" opens it in $VISUAL/$EDITOR)", width)))
	}
	if len(lines) > height {
		lines = lines[:maxInt(1, height)]
	}
	view := strings.Join(lines, "\n")
	if state.themePicker != nil {
		view = overlay.Center(view, s.renderThemePicker(styles, width, height), width, height)
	}
	return view
}

// renderThemePicker draws the scrollable theme list. The highlighted palette is
// applied for preview; only enter commits it to the form.
func (s SettingsScreen) renderThemePicker(styles theme.Styles, width, height int) string {
	state := s.state
	picker := state.themePicker

	// The popup adds one border cell per side and two padding cells per side.
	const frame = 6
	totalWidth := width - 8
	if totalWidth > 60 {
		totalWidth = 60
	}
	if totalWidth < 24+frame {
		totalWidth = maxInt(18+frame, width-2)
	}
	textWidth := maxInt(12, totalWidth-frame)
	boxWidth := textWidth + 4

	// Keep the border inside short terminals: the hint and footer are dropped
	// before any row or border is cut.
	showHint := height >= 14
	showFooter := height >= 11
	chrome := 4
	if showHint {
		chrome++
	}
	if showFooter {
		chrome += 2
	}
	maxRows := height - chrome
	if maxRows > 14 {
		maxRows = 14
	}
	if maxRows < 1 {
		maxRows = 1
	}
	if maxRows > len(state.themes) {
		maxRows = len(state.themes)
	}
	if picker.cursor < picker.offset {
		picker.offset = picker.cursor
	}
	if picker.cursor >= picker.offset+maxRows {
		picker.offset = picker.cursor - maxRows + 1
	}
	end := picker.offset + maxRows
	if end > len(state.themes) {
		end = len(state.themes)
	}

	lines := []string{styles.Title.Render(truncatePlain("Themes", textWidth))}
	if showHint {
		lines = append(lines, styles.Muted.Render(truncatePlain(
			"Preview applies live. enter chooses, esc cancels.", textWidth)))
	}
	lines = append(lines, "")
	for index := picker.offset; index < end; index++ {
		name := state.themes[index]
		description := ""
		if palette, ok := theme.Get(name); ok {
			description = palette.Description
		}
		prefix := styles.Muted.Render("  ")
		style := styles.Body
		if index == picker.cursor {
			prefix = styles.Accent.Render("› ")
			style = styles.Accent
		}
		row := prefix + style.Render(truncatePlain(name, maxInt(4, textWidth-2)))
		remaining := textWidth - lipgloss.Width(row) - 2
		if description != "" && remaining > 4 {
			row += "  " + styles.Muted.Render(truncatePlain(description, remaining))
		}
		if pad := textWidth - lipgloss.Width(row); pad > 0 {
			row += strings.Repeat(" ", pad)
		}
		lines = append(lines, row)
	}
	if showFooter {
		lines = append(lines,
			"",
			styles.Muted.Render(truncatePlain("j/k scroll  g/G first/last  enter choose  esc cancel", textWidth)),
		)
	}
	return styles.Popup.Width(boxWidth).Render(strings.Join(lines, "\n"))
}

func (s *settingsState) ensureVisible(height int) {
	entries := s.entries()
	if len(entries) == 0 {
		s.cursor = 0
		s.offset = 0
		return
	}
	s.cursor = clampInt(s.cursor, 0, len(entries)-1)
	if s.cursor < s.offset {
		s.offset = s.cursor
	}
	if s.cursor >= s.offset+height {
		s.offset = s.cursor - height + 1
	}
	maxOffset := len(entries) - height
	if maxOffset < 0 {
		maxOffset = 0
	}
	s.offset = clampInt(s.offset, 0, maxOffset)
}
