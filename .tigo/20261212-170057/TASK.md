# Add a focusable file preview side panel to the Explorer

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: ui, explorer

The Explorer needs a togglable preview panel for the entry under the cursor. The panel docks on the right side and takes 30% of the width by default, configurable in Settings. It must be focusable and scrollable, and must not read unbounded data into memory.

Behavior locked with the user:
- `p` toggles the panel and `ctrl+p` moves the keyboard into or out of it. Both actions are rebindable in `[keys.explorer]`.
- The panel starts closed. `ui.preview_enabled` can open it at startup.
- Text files are word-wrapped. At most `ui.preview_max_bytes` (1 MiB by default, 0 means the default) is read; a notice shows the real file size when the preview is truncated.
- Binary files show name, type, size, modified time, MIME, and probe fields instead of content.
- Directories show the immediate entry count, the file/directory split, and the first ten children. No recursive size walk.
- While focused: `j`/`k`, arrows, `pgup`/`pgdown`, `g`/`G`, and the mouse wheel scroll; `esc` or `ctrl+p` returns to the listing; `p` hides the panel.
- A right-docked terminal takes precedence: the preview hides while the terminal split is visible and returns when the terminal is minimized or closed.
- Settings exposes `ui.preview_width` (15-60%, default 30), `ui.preview_max_bytes`, and `ui.preview_enabled`.

Acceptance: preview follows the cursor and refreshes on reload/external changes; huge text files stay near the byte cap; docs and CHANGELOG updated; gofmt, vet, golangci-lint, tests, and cross builds pass.
