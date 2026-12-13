package screens

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/MPCodeWriter21/digo-tui/internal/explorer"
	"github.com/MPCodeWriter21/digo-tui/internal/icons"
	"github.com/MPCodeWriter21/digo-tui/internal/keymap"
	"github.com/MPCodeWriter21/digo-tui/internal/ui/theme"
)

// explorerNavItems are the clickable toolbar chips on the Explorer's navigation
// row. The row replaces the old blank spacer, so the list keeps its geometry.
var explorerNavItems = []Action{
	{ID: "back", Label: "[back]"},
	{ID: "forward", Label: "[forward]"},
	{ID: "up", Label: "[up]"},
	{ID: "reload", Label: "[reload]"},
	{ID: "analyze", Label: "[analyze]"},
	{ID: "menu", Label: "[menu]"},
}

// explorerNavIcons replaces the labels with one-cell nerd font glyphs padded by
// two spaces, so every button keeps the same five-cell width.
var explorerNavIcons = []Action{
	{ID: "back", Label: icons.Button(icons.BackIcon)},
	{ID: "forward", Label: icons.Button(icons.ForwardIcon)},
	{ID: "up", Label: icons.Button(icons.UpIcon)},
	{ID: "reload", Label: icons.Button(icons.ReloadIcon)},
	{ID: "analyze", Label: icons.Button(icons.AnalyzeIcon)},
	{ID: "menu", Label: icons.Button(icons.MenuIcon)},
}

// explorerNavActions returns the chips for the current font setting.
func explorerNavActions(nerdFonts bool) []Action {
	if nerdFonts {
		return explorerNavIcons
	}
	return explorerNavItems
}

// renderExplorerNav draws the navigation row. hoverID tints one chip. It draws
// nothing when mouse support is off.
func renderExplorerNav(styles theme.Styles, width int, hoverID string, nerdFonts, mouse bool) string {
	if !mouse {
		return ""
	}
	bar, _ := renderActionBar(styles, explorerNavActions(nerdFonts), width, hoverID)
	return bar
}

// explorerNavHit resolves a click on the navigation row.
func explorerNavHit(styles theme.Styles, width int, nerdFonts bool, event MouseEvent) (string, bool) {
	return actionBarHit(styles, explorerNavActions(nerdFonts), width, event.X, event.Y, 3, event)
}

// explorerContextMenu builds the right-click menu for the focused entry or the
// active selection. Items that cannot run are disabled, not hidden.
func (e FileExplorer) explorerContextMenu(x, y int) *ContextMenu {
	state := e.state
	keys := state.options.Keys

	entry, hasEntry := explorer.Entry{}, false
	if state.cursor >= 0 && state.cursor < len(state.entries) {
		entry = state.entries[state.cursor]
		hasEntry = true
	}
	selected := len(state.selected)

	title := "Actions"
	switch {
	case selected > 1:
		title = fmt.Sprintf("Actions · %d selected", selected)
	case hasEntry:
		name := entry.Name
		if entry.IsDir {
			name += "/"
		}
		title = "Actions · " + name
	}

	_, hasParent := explorer.Parent(state.cwd)
	canBack := state.historyPos > 0
	canForward := state.historyPos >= 0 && state.historyPos+1 < len(state.history)
	isFile := hasEntry && !entry.IsDir
	canDelete := hasEntry || selected > 0

	items := []ContextMenuItem{
		{ID: "open", Label: "Open", Section: "Navigation", Shortcut: menuKey(keys, "explorer", "open"), Disabled: !hasEntry},
		{ID: "up", Label: "Parent folder", Shortcut: menuKey(keys, "explorer", "parent"), Disabled: !hasParent},
		{ID: "back", Label: "Back", Shortcut: menuKey(keys, "explorer", "history_back"), Disabled: !canBack},
		{ID: "forward", Label: "Forward", Shortcut: menuKey(keys, "explorer", "history_forward"), Disabled: !canForward},
		{ID: "refresh", Label: "Reload", Shortcut: menuKey(keys, "explorer", "refresh")},
		{ID: "copy_path", Label: "Copy path", Section: "Clipboard", Shortcut: menuKey(keys, "explorer", "copy_path"), Disabled: !hasEntry},
		{ID: "info", Label: "File info", Section: "File", Shortcut: menuKey(keys, "explorer", "info"), Disabled: !hasEntry},
		{ID: "edit", Label: "Edit file", Shortcut: menuKey(keys, "explorer", "edit"), Disabled: !isFile},
		{ID: "rename", Label: "Rename", Shortcut: menuKey(keys, "explorer", "rename_file"), Disabled: !hasEntry},
		{ID: "new_folder", Label: "New folder", Shortcut: menuKey(keys, "explorer", "new_folder")},
		{ID: "new_file", Label: "New file", Shortcut: menuKey(keys, "explorer", "new_file")},
		{ID: "analyze", Label: "Analyze", Section: "Analysis", Shortcut: menuKey(keys, "explorer", "analysis")},
		{ID: "delete", Label: "Delete", Section: "Danger", Shortcut: menuKey(keys, "explorer", "delete"), Danger: true, Disabled: !canDelete},
	}
	return NewContextMenu(title, x, y, items)
}

// handleMenuKey drives the context menu.
func (e FileExplorer) handleMenuKey(key tea.KeyMsg) (Screen, tea.Cmd) {
	menu := e.state.menu
	if menu == nil {
		return e, nil
	}
	id, closed, _ := menu.handleKey(key)
	if id != "" {
		return e.runMenuAction(id)
	}
	if closed {
		e.state.menu = nil
	}
	return e, nil
}

// runNavAction runs one clickable navigation chip.
func (e FileExplorer) runNavAction(id string) (Screen, tea.Cmd) {
	switch id {
	case "back":
		return e.navigateHistory(-1)
	case "forward":
		return e.navigateHistory(1)
	case "up":
		if parent, ok := explorer.Parent(e.state.cwd); ok {
			return e, e.state.navigate(parent, e.state.cwd)
		}
		e.state.status = "Already at the filesystem root."
	case "reload":
		return e, e.state.refresh()
	case "analyze":
		e.state.analysisMenu = true
		e.state.analysisCursor = 0
	case "menu":
		e.state.menu = e.explorerContextMenu(1, 4)
	}
	return e, nil
}

// runMenuAction closes the menu and runs one command.
func (e FileExplorer) runMenuAction(id string) (Screen, tea.Cmd) {
	e.state.menu = nil
	switch id {
	case "open":
		return e.activate()
	case "back":
		return e.navigateHistory(-1)
	case "forward":
		return e.navigateHistory(1)
	case "up":
		if parent, ok := explorer.Parent(e.state.cwd); ok {
			return e, e.state.navigate(parent, e.state.cwd)
		}
		e.state.status = "Already at the filesystem root."
	case "refresh":
		return e, e.state.refresh()
	case "analyze":
		e.state.analysisMenu = true
		e.state.analysisCursor = 0
	case "copy_path":
		return e.copyFocused()
	case "info":
		return e.openInfo()
	case "edit":
		return e.openEditor()
	case "rename":
		return e.startSingleRename()
	case "new_folder":
		return e.startPrompt(promptNewFolder)
	case "new_file":
		return e.startPrompt(promptNewFile)
	case "delete":
		return e.openDeleteDialog()
	}
	return e, nil
}

// handleMenuMouse handles hover, clicks, and wheel movement over the open menu.
func (e FileExplorer) handleMenuMouse(styles theme.Styles, width, height int, event MouseEvent) (Screen, tea.Cmd) {
	menu := e.state.menu
	if menu == nil {
		return e, nil
	}
	id, closed := menu.handleMouse(styles, width, height, event)
	if id != "" {
		return e.runMenuAction(id)
	}
	if closed {
		menu = nil
		e.state.menu = nil
	}
	return e, nil
}

// handleMenuHover moves the menu highlight to the row under the pointer.
func (e FileExplorer) handleMenuHover(styles theme.Styles, width, height int, event MouseEvent) Screen {
	if e.state.menu == nil {
		return e
	}
	e.state.menu.hover(styles, width, height, event)
	return e
}

// openMenuAt opens the context menu at a content-relative cell.
func (e FileExplorer) openMenuAt(x, y int) (Screen, tea.Cmd) {
	if x < 0 {
		x = 0
	}
	if y < 0 {
		y = 0
	}
	e.state.menu = e.explorerContextMenu(x, y)
	return e, nil
}

// explorerMenuView places the menu at the clicked cell.
func (e FileExplorer) explorerMenuView(styles theme.Styles, base string, width, height int) string {
	menu := e.state.menu
	if menu == nil {
		return base
	}
	return menu.Overlay(base, styles, width, height)
}

// menuKey returns the first configured key for an action, or "" when the
// action is unbound.
func menuKey(keys keymap.Map, screen, action string) string {
	bindings := keys.Keys(screen, action)
	if len(bindings) == 0 {
		return ""
	}
	return keymap.DisplayKey(bindings[0])
}
