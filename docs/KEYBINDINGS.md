# Keys and help

Every tab has its own shortcut list. Press `?` to open a floating help popup
over the current screen; the popup shows global shortcuts and the active tab's
shortcuts in titled sections. It scrolls with `j`/`k`, the arrows, `pgup`/
`pgdown`, `home`/`end`, or the wheel. Press `?` or `esc` to close it.

## Global

| Key | Action |
| --- | --- |
| `tab` / `shift+tab` | Next / previous screen |
| `1`-`7` | Jump to Explorer, Overview, Duplicates, Temp files, Statistics, Settings, or System |
| `?` / `esc` | Open / close help |
| `q` / `ctrl+c` | Quit |

## Mouse

Mouse reporting is on by default; set `ui.mouse = false` to turn it off.

| Gesture | Action |
| --- | --- |
| Click a tab | Activate that tab. When the bar overflows, the compact tab cycles to the next tab on a click. |
| Wheel over the tab bar | Cycle tabs; wheel down goes forward. |
| Wheel over the content | Scroll the active list by a small page step. |
| Move the pointer | Tint the row, action chip, tab, or menu item under it. The cursor and the active tab do not change. |
| Click a list row | Select it. In Settings it moves the focused field or section header. |
| Double click a row | Run the row's primary action: open in Explorer, file info in Duplicates and Temp files, activate the field or fold the section in Settings. |
| Click an action chip | Run that chip. Every tab paints one row of `[bracketed]` chips under the status line while `ui.mouse` is on; turning mouse support off hides the row. |
| Right click a list | Open the shared context menu at the pointer. It groups the actions that apply to the tab, shows the configured shortcut next to each command, greys out commands that cannot run, and paints Delete with the error color. The Explorer menu adds navigation, clipboard, and create actions; the Overview, Duplicate finder, Temp files, and Statistics menus cover their scan and file actions. `esc`, `q`, or a click outside closes it. |
| Mouse back / forward button | Move through the Explorer history. |
| Click outside a popup | Cancel a delete, rename, or move confirmation, or close help, file info, paste, and prompts. A click outside a focused terminal detaches it. |
| Click a terminal dock chip | Restore that minimized terminal session. The wheel over the dock restores the first minimized session. |
| Click a popup action row | Run paste in the paste popup, hash in the file-info popup, close file info, or pick a target in the Analyze directory popup. The minimum-size, rename, move, delete, and text prompt popups expose their confirm and cancel buttons as `[bracketed]` chips. Moving the pointer over the Analyze directory rows moves its highlight. |
| Click a rule row | Select that duplicate rule clause. A double click opens its parameter editor, the same as `enter`. |
| Click a rule editor button | Add or remove a clause or group, cycle the clause type, switch `AND`/`OR`, open the parameter editor, save and scan, reset, or cancel. |
| Click a Settings footer button | Save the form, revert to the last saved configuration, or load the defaults. |

The action chips replace the blank spacer row above each list, so the list
geometry does not move. The Explorer row reads
`[back] [forward] [up] [reload] [analyze] [menu]`; Duplicates, Temp files, and
Statistics show `[scan] [cancel]` plus their own options; Overview shows
`[scan] [cancel]`. With `ui.nerd_fonts` on, every action row swaps its text
labels for one nerd font glyph per button, padded by two spaces instead of
brackets; every icon button is exactly five cells wide. A chip hit-tests by its
exact rendered cells, so a click on the gap or on the last character decides
correctly. Setting `ui.mouse` to false hides the chip row and disables hover
until the setting is turned back on.

The delete dialog follows the same rules as its keys. The trash confirm and
cancel buttons work with a click. A permanent deletion still needs `delete`
typed on the keyboard before its confirm button does anything. Clicks on the
header and footer do nothing. The tab bar and content coordinates are recomputed
from the current terminal size on every event.

## Custom keybindings

Bindings live in the `[keys]` tables of the TOML config. Each entry replaces the
whole key list for one action; actions you omit keep their defaults. There is no
in-app rebinding editor: edit the config file, or open it with `E` on Settings.

```toml
[keys.global]
quit = ["ctrl+q"]

[keys.explorer]
move_down = ["j", "down"]
analysis = ["w"]

# TOML needs the backslash escaped in a basic string.
# A literal string avoids the escape: terminal_focus = ['ctrl+\']
terminal_focus = ["ctrl+\\"]
```

The settings screen shows the keymap read-only, reports how many actions are
overridden, and names the loaded config file. See
[CONFIGURATION.md](CONFIGURATION.md) for config discovery, saving, and the
external editor.

### When changes apply

- The keymap is built at startup. An invalid keymap stops startup with
  `invalid keymap: ...` before the TUI opens.
- `E` on Settings opens the config file in `$VISUAL`/`$EDITOR`. A successful
  exit reloads the file and applies the keymap and theme live. If the file is
  invalid, the running keymap stays in place and the parse error is shown.
- Editing the file outside Digo takes effect on the next start. The config file
  is not watched.
- `?` shows the effective bindings for the active tab, so the help always
  reflects overrides. Removed defaults disappear from the list.
- Delete an entry, or set it back to its default keys, to restore the default.
  Deleting every `[keys]` table restores the whole keymap.

### Key names

- Named keys are lowercase: `enter`, `esc`, `tab`, `shift+tab`, `backspace`,
  `delete`, `insert`, `home`, `end`, `pgup`, `pgdown`, `up`, `down`, `left`,
  `right`, and `f1` through `f20`.
- `space` is accepted as an alias for the space bar. Digo stores it as `" "`.
- Any other single character is a key: letters, digits, punctuation, and
  symbols. Letters are case-sensitive: `j` and `J` are different keys.
- Modifiers are `ctrl+`, `alt+`, and `shift+`, added to a named key or to one
  character, for example `ctrl+q`, `alt+enter`, `shift+up`, `ctrl+\`, or
  ``alt+` ``. The prefix is lowercase; `Ctrl+Q` is invalid.
- A shifted letter arrives as its uppercase character. Write `J`, not
  `shift+j`, for a capital letter. `shift+` does work for named keys such as
  `shift+tab`, `shift+up`, `shift+home`, and `shift+end`.
- Only one modifier prefix is allowed per key. Combinations such as
  `ctrl+alt+k` are rejected.
- In a TOML basic string, escape a backslash: `"ctrl+\\"`. A literal string
  keeps it as written: `'ctrl+\'`. A backtick needs no escape: ``"alt+`"``.
- For terminal actions, Digo treats `ctrl+@` the same as ``ctrl+` `` because
  some terminals report that key code for the Ctrl+backtick chord.

### Rules and validation

- A key list replaces the action's built-in keys completely. A key you drop
  stops working for that action; it does not fall back to the default. Other
  screens keep their own lists.
- An empty list is an error. Use one key minimum: `move_down = ["x"]`.
- The same key can appear once in a list. Listing it twice is an error.
- Two actions in one screen cannot share a key. The check includes the defaults
  of actions you did not override, so `move_down = ["k"]` conflicts with
  `move_up` even though `move_up` is omitted.
- A tab cannot use a key bound in `[keys.global]`. This applies to the effective
  global list, including its defaults.
- Digits `1` through `9` are reserved for jumping between tabs in every screen,
  including `global`. They cannot be rebound.
- `ctrl+c` always quits outside a focused terminal. It may only be bound to
  `keys.global.quit`; binding it to another action is rejected.
- Errors name the table and action, for example
  `keys.explorer.move_down: key "k" conflicts with keys.explorer.move_up`.

### Actions and default keys

The tables below list every configurable action with its built-in keys. These
are the keys you replace when you add a `[keys.<screen>]` entry.

#### `global`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `next_screen` | `tab` | next screen |
| `previous_screen` | `shift+tab` | previous screen |
| `help` | `?` | open or close help |
| `quit` | `q`, `ctrl+c` | quit |

#### `explorer`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first entry |
| `last` | `G`, `end` | last entry |
| `open` | `enter` | open entry |
| `enter_dir` | `l`, `right` | enter directory |
| `parent` | `h`, `left`, `backspace` | go to parent |
| `select` | `space` | select entry |
| `select_all` | `A` | select all |
| `invert` | `I` | invert selection |
| `clear` | `esc` | clear selection |
| `filter` | `/` | filter by name |
| `find_name` | `f` | find names |
| `find_content` | `c` | find contents |
| `jump` | `J` | jump to path |
| `sizes` | `z` | directory sizes |
| `copy_path` | `y` | copy path |
| `copy_selected` | `Y` | copy selected paths |
| `reveal` | `o` | reveal |
| `analysis` | `a` | analyze |
| `overview` | `O` | full overview |
| `delete` | `d`, `delete` | delete selected |
| `rename` | `n` | batch rename |
| `move` | `v` | batch move |
| `undo` | `u` | undo batch |
| `redo` | `ctrl+r` | redo the undone batch |
| `rename_file` | `R`, `f2` | rename file |
| `new_folder` | `N` | new folder |
| `new_file` | `F` | new file |
| `edit` | `e` | edit in `$EDITOR` |
| `info` | `i` | file info |
| `preview` | `p` | toggle the file preview |
| `preview_focus` | `ctrl+p` | focus or leave the file preview |
| `terminal` | `t` | open a shell here |
| `terminal_focus` | `ctrl+\` | focus or detach the terminal |
| `terminal_switch` | `T` | list terminal sessions |
| `terminal_minimize` | ``alt+` `` | minimize or restore the terminal |
| `terminal_close` | `D` | close the terminal |
| `terminal_split` | `\|` | cycle terminal docking |
| `copy_files` | `C` | copy files |
| `cut_files` | `X` | cut files |
| `paste` | `P` | paste files |
| `history_back` | `[` | back in history |
| `history_forward` | `]` | forward in history |
| `home` | `~` | home directory |
| `hidden` | `.`, `H` | toggle hidden |
| `sort` | `s` | cycle sort |
| `reverse` | `S` | reverse sort |
| `refresh` | `r` | reload |
| `extend_up` | `shift+up` | extend up |
| `extend_down` | `shift+down` | extend down |
| `extend_home` | `shift+home` | extend to first |
| `extend_end` | `shift+end` | extend to last |

#### `overview`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `scan` | `s` | run full analysis |
| `cancel` | `c` | cancel scan |
| `refresh` | `r` | rerun the analysis |
| `activate` | `enter` | open section or file info |
| `reveal_in_explorer` | `ctrl+o` | show in the Explorer |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first row |
| `last` | `G`, `end` | last row |

#### `duplicates`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `scan` | `enter`, `s` | start scan |
| `cancel` | `c` | cancel scan |
| `min_size` | `m`, `min` | minimum size |
| `rules` | `R` | edit duplicate rules |
| `scope` | `T` | files / directories / both |
| `select_one_copy` | `D` | select one copy per group |
| `select_all_but_newest` | `N` | select all but newest |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first row |
| `last` | `G`, `end` | last row |
| `select` | `space` | select item |
| `select_all` | `A` | select all |
| `clear` | `esc` | clear selection |
| `copy_path` | `y` | copy path |
| `copy_selected` | `Y` | copy selected paths |
| `reveal` | `o` | reveal |
| `reveal_in_explorer` | `ctrl+o` | show in the Explorer |
| `info` | `i` | file info |
| `next_group` | `J` | next group |
| `previous_group` | `K` | previous group |
| `delete` | `d`, `delete` | delete selected |
| `rename` | `n` | batch rename |
| `move` | `v` | batch move |
| `undo` | `u` | undo last batch |
| `redo` | `ctrl+r` | redo the undone batch |

#### `temp`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `scan` | `enter`, `s` | start scan |
| `cancel` | `c` | cancel scan |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first row |
| `last` | `G`, `end` | last row |
| `select` | `space` | select item |
| `select_all` | `A` | select all |
| `clear` | `esc` | clear selection |
| `copy_path` | `y` | copy path |
| `copy_selected` | `Y` | copy selected paths |
| `reveal` | `o` | reveal |
| `reveal_in_explorer` | `ctrl+o` | show in the Explorer |
| `info` | `i` | file info |
| `next_group` | `J` | next group |
| `previous_group` | `K` | previous group |
| `delete` | `d`, `delete` | delete selected |
| `rename` | `n` | batch rename |
| `move` | `v` | batch move |
| `undo` | `u` | undo last batch |
| `redo` | `ctrl+r` | redo the undone batch |

#### `stats`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `scan` | `enter`, `s` | start scan |
| `cancel` | `c` | cancel scan |
| `toggle_tree` | `t` | toggle tree scan |
| `sort_by` | `b` | sort by count or size |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first row |
| `last` | `G`, `end` | last row |

#### `settings`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `move_down` | `j`, `down` | move down |
| `move_up` | `k`, `up` | move up |
| `first` | `g`, `home` | first field |
| `last` | `G`, `end` | last field |
| `previous_group` | `[` | previous section |
| `next_group` | `]` | next section |
| `filter` | `/` | filter settings |
| `activate` | `enter` | edit or cycle |
| `toggle` | `space` | toggle a boolean |
| `decrease` | `left` | decrease or cycle back |
| `increase` | `right` | increase or cycle |
| `save` | `s` | validate and save |
| `defaults` | `r` | load defaults |
| `revert` | `esc` | revert changes |
| `edit_file` | `E` | open the config in `$EDITOR` |

#### `system`

| Action | Default keys | Meaning |
| --- | --- | --- |
| `refresh` | `r`, `R` | refresh inventory |
| `move_down` | `j`, `down` | scroll down |
| `move_up` | `k`, `up` | scroll up |
| `first` | `g`, `home` | top |
| `last` | `G`, `end` | bottom |
| `page_down` | `pgdown` | page down |
| `page_up` | `pgup` | page up |

### Keys and gestures that are fixed

Some keys belong to the router, a popup, or the focused shell. They are not in
the keymap and cannot be rebound:

- `1` through `7` jump to the seven tabs. `8` and `9` are held for later tabs
  and do nothing today. All digits `1` through `9` are reserved.
- `ctrl+c` quits, except while a terminal has the keyboard. It works while a
  text prompt or the help popup is open.
- Mouse gestures are fixed: tab clicks, wheel scrolling, row clicks, double
  clicks, action chips, right-click menus, history buttons, and popup button
  clicks. `ui.mouse = false` turns them all off. See the Mouse section.
- The help popup scrolls with `j`/`k`, the arrows, `pgup`/`pgdown`, `home`,
  `end`, and the wheel; `?` and `esc` close it.
- Text prompts, the paste popup, the rename and move popups, the duplicate rule
  editor, the theme picker, the delete confirmation, the file-info panel, and
  the context menu have fixed keys. The tables later in this document list them.
  Typing, `enter`, and `esc` always do their popup action even if the same key is
  bound elsewhere.
- A tall rename or move popup keeps its title and action bar pinned. The body
  scrolls with `pgup`/`pgdown`, `ctrl+home`/`ctrl+end`, or the wheel and shows
  the visible row range in the footer.
- While a terminal has the keyboard, every key goes to the shell. Only the
  configured `ctrl+` and `alt+` chords for the terminal actions are intercepted,
  plus the first key of `terminal_focus`, which always detaches. Keep that first
  key a chord, or the shell cannot receive it. A plain key assigned to
  `terminal_switch` or `terminal_close` works only after you detach from the
  shell. `terminal_minimize` works while focused when it is a chord.



## Explorer

| Key | Action |
| --- | --- |
| `enter` / `l` | Open a directory or file |
| `h` / `left` / `backspace` | Go to the parent directory |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last entry |
| `space` | Select the focused entry |
| `shift+up` / `shift+down` | Extend the selection by one row |
| `shift+home` / `shift+end` | Extend the selection to the first / last row |
| `A` / `I` / `esc` | Select all / invert / clear the selection |
| `y` | Copy the focused path |
| `Y` | Copy the selected paths, one per line; falls back to the focused path |
| `C` / `X` / `P` | Copy / cut / paste files |
| `R` / `f2` | Rename the focused entry |
| `N` / `F` | Create a folder / empty file |
| `e` | Edit the focused file in `$VISUAL` or `$EDITOR` |
| `i` | Open the file info panel |
| `p` | Show or hide the file preview panel |
| `ctrl+p` | Focus or leave the file preview panel |
| `t` | Start a shell in the focused directory |
| `ctrl+\` | Focus or detach the terminal |
| ``alt+` `` | Minimize the terminal, or restore it |
| `T` / `D` | Session list / close the terminal |
| `|` | Cycle the terminal docking mode |
| `o` | Reveal the focused entry in the file manager |
| `/` | Filter the current listing by name |
| `f` / `c` | Search names / names and contents recursively |
| `J` | Jump to a full or relative path |
| `[` / `]` | Previous / next directory in history |
| `~` | Home directory |
| `z` | Show or hide directory sizes |
| `a` | Open the analysis menu |
| `O` | Open the full Overview tab and scan the focused directory |
| `n` / `v` | Batch rename / move selected entries or the cursor entry |
| `u` / `ctrl+r` | Undo / redo the last batch rename or move |
| `d` / `delete` | Delete selected entries |
| `.` / `H` | Toggle hidden entries |
| `s` / `S` | Cycle sort / reverse order |
| `r` | Reload the directory |

The listing refreshes automatically when the watched directory changes on
disk; `r` is still the explicit reload.

`t` opens a real shell session in the focused directory. While a terminal is
focused every key goes to the shell, including `q`, `tab`, digits, and the
plain-key terminal actions such as `T` and `D`; `ctrl+\` detaches. The
``alt+` `` chord minimizes or restores the pane without detaching, even while
the shell has the keyboard. See [TERMINAL.md](TERMINAL.md) for sessions,
docking, the session list, the minimize dock, and cleanup.

`z` starts background walks for every directory in the listing. Rows show a
placeholder until a size is ready. Finished sizes are cached, so navigation,
hidden-file changes, and toggling `z` reuse them; only `r` reloads and
recomputes them. Sorting by size uses the measured directory sizes.

The analysis menu runs the full overview, the duplicate finder, the temp-file
finder, or the file-type statistics on a directory without leaving the Explorer.
The target is the focused directory, or the Explorer's current directory when
the cursor is on a file. Choosing an entry switches to that tab and starts the
scan immediately. `O` skips the menu and starts the overview directly.

## Overview

| Key | Action |
| --- | --- |
| `enter` | Start the analysis, or open the focused section link |
| `s` / `r` | Start or rerun the analysis |
| `c` | Cancel the running analysis |
| `ctrl+o` | Show the focused file or directory in the Explorer |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last row |

Section links open Statistics, the Duplicate finder, Temp files, or the file
info panel. See [OVERVIEW.md](OVERVIEW.md).

## Duplicates

| Key | Action |
| --- | --- |
| `enter` / `s` | Start a duplicate scan |
| `c` | Cancel a running scan |
| `m` | Set the minimum file size |
| `R` | Open the duplicate rule editor |
| `T` | Cycle the scan scope: files, directories, both |
| `D` | Select the oldest copy of every directory group |
| `N` | Select every directory copy except the newest |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last row |
| `space` | Select a file or group |
| `y` / `Y` | Copy the focused path or the selected paths |
| `A` / `esc` | Select all exact groups / clear the selection (fuzzy groups are skipped) |
| `J` / `K` | Next / previous group |
| `o` / `i` | Reveal the focused file / open file info |
| `ctrl+o` | Show the focused file or directory copy in the Explorer |
| `n` / `v` | Batch rename / move selected files, or the focused group |
| `u` / `ctrl+r` | Undo / redo the last batch rename or move |
| `d` / `delete` | Delete selected files |

The rule editor keys are fixed:

| Key | Action |
| --- | --- |
| `j` / `k` | Move between clauses |
| `a` / `A` | Add a clause to the current group / add a group |
| `x` / `delete` | Remove the selected clause or an empty group |
| `h` / `l` | Cycle the clause type backwards / forwards |
| `o` | Toggle AND/OR: split the clause into a new group or merge it into the previous one |
| `enter` | Edit the clause parameter (`sample_bytes` or `fuzzy_threshold`) |
| `s` | Validate, save the rules, and start a scan |
| `r` | Reset the editor to the active rules |
| `esc` | Close without changes |

## Statistics

| Key | Action |
| --- | --- |
| `enter` / `s` | Scan file types |
| `c` | Cancel a running scan |
| `t` | Toggle whole-tree and current-directory scope |
| `b` | Sort by total size or file count |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last row |

## Temp files

| Key | Action |
| --- | --- |
| `enter` / `s` | Start a temp-file scan |
| `c` | Cancel a running scan |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last row |
| `space` | Select an item or category |
| `y` / `Y` | Copy the focused path or the selected paths |
| `A` / `esc` | Select all / clear the selection |
| `J` / `K` | Next / previous category |
| `o` / `i` | Reveal the focused item / open file info |
| `ctrl+o` | Show the focused item in the Explorer |
| `n` / `v` | Batch rename / move selected items, or the focused category |
| `u` / `ctrl+r` | Undo / redo the last batch rename or move |
| `d` / `delete` | Delete selected items |

## Settings

| Key | Action |
| --- | --- |
| `j` / `k` | Move down / up |
| `g` / `G` | First / last row |
| `[` / `]` | Jump to the previous / next section |
| `/` | Filter settings by label, key, hint, section, or value |
| `enter` | Edit a value, open the theme picker, cycle a choice, toggle a boolean, or fold a section |
| `space` | Toggle a boolean or fold a section |
| `left` / `right` | Cycle a choice or adjust a number |
| `s` | Validate and save to the loaded config file |
| `r` | Load defaults without saving |
| `esc` | Clear the filter, or revert to the last saved configuration |
| `E` | Open the loaded config file in `$VISUAL`/`$EDITOR`, then reload it |

The form is split into collapsible sections: Interface, Explorer, Analysis,
Duplicates, Temp files, Terminal, and Deletion. A folded section keeps its
header row so it can be opened again, and the cursor skips its fields.

Filtering is live while the prompt is open and matches labels, keys, hints,
section names, and current values. `enter` keeps the filter applied so the
arrows can still edit values; `esc` inside the prompt, or `esc` on the list,
clears it. A filter ignores folded sections so every match stays reachable.

Changed fields carry a `•` marker and the footer counts them in `s save (N)`.

The `Keybindings` row is read-only. It reports how many actions are overridden
and points at the loaded config file; see [Custom keybindings](#custom-keybindings).

`E` opens the file at the resolved write path, creating it from the form values
when it does not exist yet. The TUI suspends while the editor runs. When the
editor exits, the file is parsed again and the keybindings, theme, and form
values are applied without a restart; an invalid file leaves the running
configuration untouched and shows the parse error. If the form holds unsaved
edits, the first `E` asks for confirmation and the second one saves the form
first, so the external changes are never silently overwritten.

### Theme picker

The picker opens on the `Theme` row. Moving the cursor previews the palette
immediately without saving; `enter` chooses it for the form, `esc` cancels and
restores the previous palette, and `s` still saves.

| Key | Action |
| --- | --- |
| `j` / `k` | Preview next / previous theme |
| `g` / `G` | First / last theme |
| `pgup` / `pgdown` | Scroll a page |
| `enter` | Choose the highlighted theme |
| `esc` | Cancel the preview |

See [THEMES.md](THEMES.md) for the palette list and the custom theme format.

## Create, rename, and paste prompts

`R`, `N`, `F`, and `P` open centered popups. `enter` applies the typed name or
the paste plan and `esc` cancels. The paste popup cycles the collision policy
with `p`; `overwrite` needs a second `enter` or `m`.

### Text input

Every text field supports the same single-line editing keys, including the
Explorer filter, find, and jump prompts, the Settings filter and values, the
minimum-size popup, the batch rename and move fields, and the rule parameter
editor. The caret is drawn at its real position and the text scrolls
horizontally when the value is wider than the field.

| Key | Action |
| --- | --- |
| `left` / `right` | Move the caret one character |
| `ctrl+left` / `ctrl+right` | Move the caret one word |
| `home` / `end` | Move the caret to the start / end |
| `ctrl+a` / `ctrl+e` | Move the caret to the start / end |
| `backspace` / `delete` | Delete before / at the caret |
| `ctrl+u` | Clear the field |
| `ctrl+w` | Delete the word before the caret |

Pasted text is sanitized: a line break becomes one space, a tab becomes one
space, and other control characters are dropped. A paste therefore stores the
same value as typing it by hand, except for those substitutions. `enter`,
`esc`, `tab`, and the screen shortcuts still do their normal action.

## Batch rename and move popups

The body scrolls independently of the title and action bar. When the body is
taller than the terminal, the footer shows the visible row range and the
scroll keys.

| Key | Action |
| --- | --- |
| `up` / `down` or `j` / `k` | Move between fields or rules |
| `g` / `G` or `home` / `end` | First / last field or rule |
| `pgup` / `pgdown` | Scroll the body by one page |
| `ctrl+home` / `ctrl+end` | Scroll to the first / last body row |
| `enter` | Edit the field or cycle a choice |
| `space` | Rename: toggle numbering. Move: toggle create-dirs |
| `left` / `right` | Rename: adjust the choice or number. Move: change the field |
| `h` / `l` | Move: change the focused field |
| `a` | Rename: apply. Move: add a rule |
| `x` | Move: remove the focused rule |
| `[` / `]` | Move: reorder the focused rule |
| `p` | Move: cycle the collision policy |
| `m` | Move: apply |
| `esc` | Cancel |

The same text editing keys apply while a field is being edited; `enter`
commits the edit and `esc` cancels it.

## Delete confirmation

`d` opens a centered confirmation popup over the current screen. It lists the
selected paths, separates file and directory counts, and shows the total size.
Directory sizes may finish after the popup opens; the size line updates when
they do.

| Key | Action |
| --- | --- |
| `enter` / `y` | Move the selected items to the trash |
| `p` | Switch to permanent deletion |
| `esc` | Cancel |

Permanent deletion uses an error-colored border and requires typing `delete`
before `enter` confirms.

## Copying paths

`y` copies the path under the cursor. On a group or category header it copies
every path in that group or category. `Y` copies every selected path, one per
line, and falls back to the focused path when nothing is selected.

The clipboard uses the platform command-line tool:

- Windows: PowerShell `Set-Clipboard`, with `clip.exe` as a fallback.
- macOS: `pbcopy`.
- Linux and other Unix: `wl-copy`, `xclip`, or `xsel`.

If no backend is available, the status line says so and suggests the Linux
packages.

## Revealing files

`o` reveals the focused entry in the desktop file manager: Explorer selects the
entry on Windows, `open -R` on macOS, and `xdg-open` opens the parent directory
on Linux.

`ctrl+o` in the Overview, Duplicate finder, and Temp files tabs switches to the
Explorer tab instead. The Explorer opens the item's parent directory, clears any
filter or search, and puts the cursor on the item. In the Duplicate finder a
directory group reveals the focused copy root. The binding is configurable as
`reveal_in_explorer` in each screen's key table.

## File info

`i` opens the file info popup from the Explorer, Duplicate finder, or Temp
files screen.

| Key | Action |
| --- | --- |
| `j` / `k` | Inspect the next / previous entry |
| `h` | Compute SHA-256 for the focused file |
| `esc` / `i` | Close the panel |

## System

| Key | Action |
| --- | --- |
| `r` | Refresh the hardware inventory |
| `j` / `k` | Scroll down / up |
| `g` / `G` | Jump to the top / bottom |
| `pgup` / `pgdown` | Scroll by ten lines |

Collection runs in the background. Sections that the platform cannot report
show a note; see [SYSTEM.md](SYSTEM.md) for the per-platform fields.

## Statistics and Settings

The Statistics, Settings, and System tabs keep their own shortcut lists in the
tables above.
