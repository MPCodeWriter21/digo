# Text inputs cannot move the cursor, so mid-string edits are impossible

- STATUS: CLOSED
- PRIORITY: 88
- TAGS: feature, input, keybindings

Every prompt is append-only. Left/right do nothing while editing (or are consumed by a parent widget), backspace always removes the last rune, and there is no way to place the cursor inside a value. Correcting a regex in batch rename or a directory basename in the Explorer therefore means retyping everything.

Replace the ad-hoc string fields with one shared single-line input model that keeps a rune cursor position and handles editing keys consistently in insert mode:
- left/right move one rune; ctrl+left/right move by word.
- home/end (and ctrl+a/ctrl+e) move to the edges.
- backspace deletes before the cursor; delete deletes at the cursor.
- ctrl+u clears; ctrl+w deletes the previous word.
- printable runes insert at the cursor, not at the end.
- the caret is drawn at its real position instead of always trailing.
- horizontal scrolling when the value is wider than the field, so the caret stays visible.

Scope: Explorer filter, find name, find content, jump, rename file, new folder, new file; Settings filter and value editing; Duplicates minimum size; batch rename and batch move fields. Keep each screen's existing enter/esc/tab semantics and keep the app-level keymap layer from stealing editing keys.

Acceptance criteria:
- In every listed field, left/right/home/end/delete edit at the caret and render the caret there.
- Editing the middle of a long path or regex is possible without retyping.
- Values shorter than the field render identically to today.
- Tests cover insert/delete/navigation and caret position in the shared model and at least one prompt per screen.
- Paste insertion uses the sanitized path from Task(20261214-064431).
