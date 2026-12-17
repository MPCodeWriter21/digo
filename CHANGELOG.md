# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.1] - 2026-12-17

### Changed

- The Go module path is now `github.com/MPCodeWriter21/digo`, following the
  repository rename. Source installs use the new path; v1.0.0 keeps the old
  path.

## [1.0.0] - 2026-12-14

### Added

- The Digo TUI: seven tabs — Explorer, Overview, Duplicates, Temp files,
  Statistics, Settings, and System — with numbered tab switching, a configurable
  keymap, per-tab help, mouse support, and one shared context menu for lists.
- Explorer listing with size, modified time, and type columns; name, size, and
  modified sorting; hidden-file toggle; parent navigation that restores the
  cursor; a directory watcher; optional background directory sizes with
  caching; nerd-font icons; and role labels for recognized directories such as
  git repositories, virtual environments, `node_modules`, and browser profiles.
- Explorer file operations: open, edit with `$VISUAL` or `$EDITOR`, reveal in
  the desktop file manager, rename, create a folder or empty file, copy, cut,
  paste files and directory trees, and delete to the OS trash or permanently
  after confirmation. Paste handles collisions with abort, skip, auto-suffix,
  and explicitly confirmed overwrite. Cross-device cuts copy, verify, then
  remove the source.
- Explorer preview panel with configurable width, visibility, and startup
  state. Text files truncate at the panel edge or wrap, optionally with gutter
  line numbers; recognized source and configuration files are syntax
  highlighted with the active palette. Reads stop at
  `ui.preview_max_bytes` (1 MiB by default) with a truncation notice, and
  binary files and directories show metadata instead.
- Explorer search: `/` filters the current listing, `f` searches names
  recursively, `c` searches names and file contents, and `J` jumps to a typed
  or pasted path. Include and exclude filters by glob, extension, size, and age
  apply before and after analysis.
- Explorer selection, range extension, select-all, invert, and clear;
  path clipboard actions; `ctrl+o` to show the focused item in the Explorer
  from the Overview, Duplicates, and Temp files tabs; and an analysis menu that
  starts a duplicate or temp scan on the focused directory.
- Batch rename with regex or literal find and replace, prefix and suffix
  transforms, and sequential numbering. The preview reports conflicts and
  invalid names before anything changes.
- Batch move with ordered glob or regex rules and destination templates, an
  optional create-parents switch, and a first-match-wins preview grouped by
  rule. Both batch dialogs support abort, skip, auto-suffix, and explicitly
  confirmed overwrite policies.
- Undo and redo for batch rename and move in the Explorer, Duplicates, and Temp
  files tabs. `u` restores the last applied batch and `ctrl+r` reapplies it; a
  partial failure keeps the finished part as the last operation and retries the
  rest. The rename and move dialog bodies scroll with `pgup`/`pgdown`,
  `ctrl+home`/`ctrl+end`, or the wheel while the title and action bar stay
  pinned.
- Full single-line editing in every text field: arrow keys move the caret,
  `ctrl+left`/`ctrl+right` move by word, `home`/`end` and `ctrl+a`/`ctrl+e`
  jump to the edges, `backspace`/`delete` remove at the caret, and `ctrl+u`/
  `ctrl+w` clear the field or the word before it. The caret renders at its real
  position, the value scrolls horizontally in narrow fields, and pasted text
  is sanitized: line breaks and tabs become one space each and other control
  characters are dropped.
- Overview tab: one walk reports totals, file-type breakdown, largest files,
  duplicate waste, temp items, empty entries, broken symlinks, special
  directories, and scan errors. Rows open the matching detail tab or the file
  info panel, and `analysis.overview_top` bounds the listed rows.
- Duplicate finder with size and sample comparison by default and full-hash,
  full-byte, name, and media-title strategies. Composable rule groups AND their
  clauses and OR their groups; the rule editor builds, validates, saves, and
  scans without editing TOML. Clauses run cheapest first, and hashes and byte
  comparisons are cached once per file.
- Whole-directory duplicate detection compares trees bottom-up by relative
  paths, entry kinds, sizes, symlink targets, and file rules. Matching parent
  trees suppress nested matches, directory groups show copy roots and a
  shared nested file list, and the minimum file size defaults to 4 KiB.
- Media duplicate strategies: `media-name` groups the same normalized title
  across container extensions and `media-name-fuzzy` adds similar-title groups
  with a configurable threshold. Quality, source, codec, HDR, audio, language,
  edition, and release-group tags are stripped, and different episodes of one
  series stay separate.
- Duplicate scans show preparation and comparison progress, grouped wasted
  space, and selection across groups; deletion goes through the same trash
  confirmation as the Explorer.
- Temp and useless-file finder with built-in patterns, user patterns from
  `temp.patterns`, empty files and directories, and broken symlinks, with live
  progress, grouped selection, and bulk deletion.
- Statistics tab with per-extension file counts, byte totals, count and size
  percentages, and size bars, scoped to a whole tree or one directory and
  sorted by size or count.
- File info panel in the Explorer, Duplicates, and Temp files tabs. It reports
  metadata, platform identity fields, symlink targets, MIME type, archive and
  executable formats, image dimensions, audio tags and duration, video codecs
  and dimensions, and an on-demand SHA-256. Probes are pure Go, run
  asynchronously, and discard stale results when the selection moves.
- System inventory tab reporting the host, CPU, memory, GPUs, mounted and
  logical disks, and network interfaces, with asynchronous refresh. Platforms
  degrade independently when a field is not exposed; temperatures and SMART
  health appear only when readable without extra privileges.
- Embedded terminal sessions started with `t`. A real shell runs through a
  unix pty or Windows ConPTY, docks as a floating popup, a bottom split, or a
  right split, and runs in parallel with numbered session IDs. A session list
  shows the shell, state, directory, and last output line; minimized sessions
  keep running as footer chips. Sessions keep a bounded scrollback, and
  `terminal.shell`, `terminal.mode`, and `terminal.scrollback` configure them.
  Closing a running session asks first.
- Named theme registry with the Digo dark and light defaults plus eleven
  palettes: Catppuccin Mocha and Latte, Dracula, Nord, Gruvbox dark and light,
  Solarized dark and light, Tokyo Night, Atom One Dark, and Monokai. A
  scrollable picker previews a palette live, and custom palettes load from
  `*.toml` files in `ui.theme_dir` or the user config `themes/` directory with
  validation and per-file error reporting.
- Editable Settings screen grouped into collapsible Interface, Explorer,
  Analysis, Duplicates, Temp files, Terminal, and Deletion sections, with live
  filtering, section jumps, a pinned header, unsaved markers, and a save count.
  Saving validates and writes the TOML file atomically; defaults can be reset
  and edits reverted. `E` opens the loaded file in `$VISUAL` or `$EDITOR` and
  reloads it after a successful exit, and saved settings apply to open screens
  without a restart.
- Mouse support across the TUI: cell-motion reporting is on by default and
  `ui.mouse = false` restores keyboard-only control. Tabs, rows, settings
  fields, theme rows, navigation and action chips, and popup buttons respond to
  clicks; the wheel scrolls the active list or a tall popup; double click
  opens, inspects, or activates; and pointer motion tints the item under it
  without moving the cursor. Destructive dialogs still require keyboard
  confirmation.
- Clickable action rows on every tab and confirm/cancel buttons in the
  minimum-size editor, batch rename and move dialogs, delete confirmation, text
  prompts, and the rule editor. With nerd fonts enabled, action buttons draw
  one icon each instead of text labels.
- Per-tab help popup with titled sections for global and active-tab shortcuts,
  keyboard and wheel scrolling, and the effective keys from the keymap.
- TOML configuration with defaults, validation, atomic saves, and project-local
  (`.digo.toml`) and user-config discovery, overridden by `--config` or
  disabled with `--no-config`. The keymap supports global and per-screen
  overrides under `[keys]`; invalid names, duplicate keys, conflicts, and
  reserved keys fail startup with a clear error.
- Cross-platform trash support: freedesktop.org trash on Linux, Finder trash on
  macOS, and the Recycle Bin on Windows, with a verified copy fallback across
  filesystems. Permanent deletion is opt-in and always confirmed.
- The scriptable CLI behind `-c` / `--cli`: `version`, the read-only analysis
  commands (`overview`, `stats`, `dupes`, `temp`, `special`, `size`), inspection
  commands (`ls`, `tree`, `search`, `info`, `system`, `themes list|show`),
  mutations (`mkdir`, `touch`, `rename`, `copy`, `move`, `delete`), batch
  commands, config commands, `open`, `reveal`, `edit`, `shell`, `clip`, trash
  commands, and shell completion. Tables are the default; `--json` emits one
  `digo.cli/v1` document. Exit codes are 0 for success, 1 for runtime errors,
  2 for usage errors, 3 for partial failures, and 130 when interrupted.
- Plan-first CLI mutations: `--dry-run` prints the plan and touches nothing;
  transfers refuse existing destinations unless `--force` is set; `delete`
  moves to the trash by default and requires `--permanent --yes` for permanent
  removal. Path lists accept arguments or `--from` / `--null` input.
- CLI batch commands `batch rename`, `batch move`, `batch undo`, `batch redo`,
  `batch list`, and `batch prune`. Applied runs write a mode-0600 JSON journal
  under the OS state directory and keep the newest 50; undo and redo work from
  a separate process. Undo marks a journal as undone, redo applies it again,
  and a new applied batch clears the undone chain. `batch list` shows each
  journal's status.
- Cross-platform release builds through GoReleaser and a tag-triggered
  workflow: Linux, macOS, and Windows on amd64 and arm64, SHA-256 checksums,
  archives with the README, license, changelog, and key docs, and version,
  commit, and build date injected at link time. CI covers formatting, vetting,
  tests, and cross-platform builds.
- Documentation in `docs/` for every tab, the CLI, configuration, filters,
  themes, keybindings, terminal sessions, deletion, release process, and the
  JSON schema, plus reproducible screenshot and demo-video scripts under
  `scripts/media`.

[Unreleased]: https://github.com/MPCodeWriter21/digo/compare/v1.0.1...HEAD
[1.0.1]: https://github.com/MPCodeWriter21/digo/releases/tag/v1.0.1
[1.0.0]: https://github.com/MPCodeWriter21/digo/releases/tag/v1.0.0
