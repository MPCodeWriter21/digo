# Themes

Digo ships a registry of named palettes. Pick one with `theme` in the config, or
open Settings, focus `Theme`, and press `enter` to browse the list. The picker
previews the highlighted palette immediately, but nothing is written until `s`
saves the configuration. `esc` cancels the preview and restores the palette that
was active before the picker opened.

An unknown theme name falls back to `digo-dark` with a footer warning. The theme
name is case-insensitive.

The CLI exposes the same registry: `digo -c themes list` prints every palette
with its source, and `digo -c themes show NAME` prints the ten colors. See
[CLI.md](CLI.md).

## What a palette controls

A palette has ten colors. Most widgets derive their style from one of these
colors, so changing the palette changes the whole interface, including the
built-in file preview highlighting.

| Key | Paints |
| --- | --- |
| `background` | The fill behind every line of every screen, including the space around popups and the help panel. The active tab label is painted in this color on the accent background. |
| `foreground` | Body text, list rows, help descriptions, popup text, and plain variables in previews. |
| `accent` | Header and tab title text, section titles, bullets, footer key hints, help keys, the active tab background, popup borders, the focused preview border, terminal chrome, and preview keywords, functions, tags, and built-ins. |
| `muted` | The header path, idle tab labels, footer text, hints, disabled or secondary cells, and preview comments (rendered italic). |
| `border` | The separator rules between the header, tab bar, content, and footer; unfocused preview borders; table rules; and terminal borders. |
| `selection` | The background of the cursor row in a list or tree, and the highlighted item in the shared context menu. |
| `selected` | The background of selected rows and the hover tint under the pointer, including hovered action chips. |
| `error` | Error status messages, the permanent-delete border, failed validation text, and preview errors, deleted text, and exceptions. |
| `success` | Success status messages, completed-scan text, and preview strings and inserted text. |
| `warning` | Warning status messages, the trash-confirmation border, prompts that need care, and preview numbers, attributes, types, constants, escapes, and special comments. |

The preview mapping is fixed; there are no separate syntax-highlighting colors.

Every line is filled with the palette background and foreground, so a light
palette stays light even when the terminal itself uses a dark background. Pick
all ten colors for the same brightness range, otherwise a single dark key can
make one widget unreadable on a light palette.

## Built-in palettes

| Name | Description |
| --- | --- |
| `digo-dark` | Default dark palette. |
| `digo-light` | Default light palette. |
| `catppuccin-mocha` | Catppuccin Mocha (dark). |
| `catppuccin-latte` | Catppuccin Latte (light). |
| `dracula` | Dracula (dark). |
| `nord` | Nord (dark). |
| `gruvbox-dark` | Gruvbox (dark). |
| `gruvbox-light` | Gruvbox (light). |
| `solarized-dark` | Solarized (dark). |
| `solarized-light` | Solarized (light). |
| `tokyo-night` | Tokyo Night (dark). |
| `one-dark` | Atom One Dark. |
| `monokai` | Monokai (dark). |

Names are case-insensitive. The palette applies the next time the UI redraws,
so a preview needs no restart; a saved config loads the same palette at
startup.

Run `digo -c themes show digo-dark` to print a palette's exact colors before
writing a custom variant.

## Custom palettes

Put `*.toml` files in the custom theme directory. The directory is
`ui.theme_dir` when set; otherwise it is the `themes` subdirectory of the user
config directory (`~/.config/digo/themes` on Linux,
`~/Library/Application Support/digo/themes` on macOS, and
`%AppData%\digo\themes` on Windows).

A relative `ui.theme_dir` resolves against the directory Digo starts in. `~` and
`~/` expand to the user home directory. An empty value selects the OS default
above.

Each file defines one palette. The file name does not matter; the `name` field
inside the file is the palette name:

```toml
# Required. The name used by `theme = "my-theme"`, the picker, and the CLI.
name = "my-theme"

# Optional. Shown in the picker and in `themes list`/`themes show`.
description = "My custom palette"

# Required. Fill behind every line, and text on accent-colored widgets.
background = "#101010"

# Required. Body and list text.
foreground = "#eeeeee"

# Required. Titles, active tab, borders, key hints, keywords, and functions.
accent = "#5cc8ff"

# Required. Path header, idle tabs, footer, hints, and comments.
muted = "#888888"

# Required. Separator rules and unfocused borders.
border = "#333333"

# Required. Cursor-row background.
selection = "#223344"

# Required. Selected-row background, hover tint, and selected menu rows.
selected = "#1a2a3a"

# Required. Error and failure text, permanent-delete border.
error = "#ff5555"

# Required. Success text and preview strings.
success = "#55ff88"

# Required. Warning text, trash-confirmation border, preview numbers.
warning = "#ffcc55"
```

Rules:

- `name` must start with a letter or digit and use only letters, digits, dots,
  dashes, or underscores. It is compared case-insensitively.
- Every color is required. Each value must be `#rgb` or `#rrggbb`; named ANSI
  colors, `rgb()`, alpha channels, and `#rrggbbaa` are rejected.
- `description` is optional and defaults to `Custom theme`.
- Unknown fields are rejected, so a typo cannot silently fall back to a
  default.
- Only `*.toml` files directly inside the directory are read. Subdirectories
  are ignored.
- Duplicate names inside one directory are rejected. The first file in name
  order wins; the later file is reported as a problem.

A custom palette with the same name as a built-in one replaces it, so a file can
tune a shipped theme without touching the application. Custom palettes that do
not replace a built-in are appended after the built-ins in the picker and in
`themes list`.

Invalid files are skipped and reported in the footer; the remaining palettes
still load. A missing directory is not an error.

Palette files are read once at startup. After you add or edit a file, restart
Digo. The Settings `E` reload re-reads the TOML config and applies its `theme`
value, but it does not rescan the theme directory. CLI commands read the
directory on every run.

## Limits

The palette is the whole theming surface. Bold weights, padding, borders,
layout, icons, and the syntax-to-color mapping are fixed. There are no per-widget
color overrides, no font settings, and no theme variables or inheritance.
`ui.nerd_fonts` and `ui.mouse` change icons and mouse behavior, not colors.
The embedded terminal draws its borders and hints from the palette; programs
running inside it choose their own ANSI colors. See
[CONFIGURATION.md](CONFIGURATION.md) for those options and
[KEYBINDINGS.md](KEYBINDINGS.md) for the keyboard.
