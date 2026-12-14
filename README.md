<div align="center">

# digo

```
 |      .-. _                |
 |      : ::_;               |
 |    .-' :.-. .--.  .--.    |
 |   ' .; :: :' .; :' .; :   |
 |   `.__.':_;`._. ;`.__.'   |
 |             .-. :         |
 |             `._.'         |
```

**Analyze and manage the files on your disk — from the terminal.**

Digo is a keyboard-first TUI written in Go that finds duplicate files, stale
and temp files, and file-type statistics, and doubles as a fast file explorer
with previews, batch operations, and safe trash-backed deletion.

[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue.svg)](LICENSE)
[![Go](https://img.shields.io/badge/Go-1.27-00ADD8?logo=go)](https://go.dev)
![Platforms](https://img.shields.io/badge/platforms-Linux%20%7C%20macOS%20%7C%20Windows-lightgrey)

[Install](#install) · [Screenshots](#screenshots) · [CLI](#cli-mode) · [Docs](#documentation)

</div>

## What it does

- **Explorer** — browse, sort, filter, preview, and inspect files; rename,
  move, copy, and delete in batches with undo and redo.
- **Overview** — one walk of a tree that reports the biggest files, duplicate
  groups, temp files, type breakdown, and special directories.
- **Duplicate finder** — size and sample comparison by default; full hash or
  full-byte comparison when you need certainty.
- **Temp and useless files** — built-in and custom patterns, empty files and
  directories, broken links.
- **Statistics** — share of files and bytes per extension, per directory or for
  the whole tree.
- **Safe deletion** — the system trash by default; permanent deletion only
  behind explicit confirmation.

Everything is keyboard driven, with a configurable keymap and thirteen built-in
themes (plus your own).

## Screenshots

Explorer with the preview panel, directory sizes, and type-aware icons:

![Explorer, digo-dark theme](docs/assets/screenshots/explorer-digo-dark.png)

One scan, every answer — file types, largest files, duplicates, temp files, and
special directories:

![Overview, catppuccin-mocha theme](docs/assets/screenshots/overview-catppuccin-mocha.png)

Duplicate groups with every copy listed and selectable:

![Duplicate finder, dracula theme](docs/assets/screenshots/duplicates-dracula.png)

| Temp files | Statistics |
| --- | --- |
| ![Temp files, gruvbox-dark theme](docs/assets/screenshots/temp-gruvbox-dark.png) | ![Statistics, nord theme](docs/assets/screenshots/statistics-nord.png) |

Live theme switching from Settings:

![Theme picker, digo-light theme](docs/assets/screenshots/settings-theme-picker.png)

| System inventory | File info |
| --- | --- |
| ![System, solarized-dark theme](docs/assets/screenshots/system-solarized-dark.png) | ![File info, tokyo-night theme](docs/assets/screenshots/file-info-tokyo-night.png) |

The light palette, for bright terminals:

![Explorer, digo-light theme](docs/assets/screenshots/explorer-digo-light.png)

## Demo

[![Digo demo tour](https://github.com/MPCodeWriter21/digo-tui/releases/download/v1.0.0/digo-demo-poster.png)](https://github.com/MPCodeWriter21/digo-tui/releases/download/v1.0.0/digo-demo.mp4)

A 35-second tour of the Explorer, Overview, Duplicates, Temp files,
Statistics, Settings, and System tabs. The video and poster are attached to
the v1.0.0 release.

## Install

**From source** (Go 1.27 or newer):

```bash
go install github.com/MPCodeWriter21/digo-tui/cmd/digo@latest
```

**From a release**: download the archive for your OS and architecture from the
[releases page](https://github.com/MPCodeWriter21/digo-tui/releases), unpack
it, and put `digo` on your `PATH`.

Then run it:

```bash
digo            # opens the current directory
digo ~/Downloads
```

## CLI mode

Every headless feature is scriptable. Tables are the default; `--json` emits
the stable `digo.cli/v1` envelope.

```bash
digo -c overview ~/Downloads             # totals, types, largest files
digo -c dupes ~/Downloads --json         # machine-readable duplicate groups
digo -c temp ~/Downloads --pattern '*.log'
digo -c stats ~/Downloads --sort size
digo -c delete ~/Downloads/old.iso --dry-run
```

Mutations are plan-first: `--dry-run` prints the plan and touches nothing, and
deleting moves files to the trash unless you pass `--permanent --yes`. See
[docs/CLI.md](docs/CLI.md) for every command and the JSON schema.

## Keys

| Key | Action |
| --- | --- |
| `j` / `k` | move |
| `enter` / `l` | open or enter |
| `h` | go to the parent directory |
| `space` | select |
| `d` | delete selection |
| `tab` / `shift+tab` | next / previous screen |
| `1`–`7` | jump to a screen |
| `?` | help |
| `q` / `ctrl+c` | quit |

Every action is configurable. See [docs/KEYBINDINGS.md](docs/KEYBINDINGS.md).

## Configuration

Digo reads `--config`, then `.digo.toml` in the start directory, then the user
config directory. Settings are editable in the Settings tab too.

```toml
theme = "catppuccin-mocha"
start_screen = "overview"

[duplicates]
strategy = "size-samples"   # or "hash", "bytes", "name"
min_size = 4096

[[filters.excludes]]
extensions = ["tmp"]
```

The full schema, defaults, and precedence live in
[docs/CONFIGURATION.md](docs/CONFIGURATION.md); themes in
[docs/THEMES.md](docs/THEMES.md).

## Documentation

| Doc | Contents |
| --- | --- |
| [Overview](docs/OVERVIEW.md) | what each screen does |
| [CLI](docs/CLI.md) | headless commands, JSON envelope |
| [Configuration](docs/CONFIGURATION.md) | config schema and defaults |
| [Keybindings](docs/KEYBINDINGS.md) | every action and key rule |
| [Themes](docs/THEMES.md) | built-in palettes and custom themes |
| [Deletion](docs/DELETION.md) | trash backends and safety model |
| [Terminal](docs/TERMINAL.md) | embedded shell sessions |
| [Architecture](docs/ARCHITECTURE.md) | package layout and data flow |

## Development

```bash
make build     # build the binary
make test      # go test ./...
make fmt       # gofmt
make lint      # golangci-lint
```

The README screenshots and the demo video are generated from the demo tree in
`scripts/media`; see `scripts/media/README.md` to regenerate them.

## License

[GPL-3.0](LICENSE).
