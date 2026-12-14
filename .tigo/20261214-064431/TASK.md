# Pasted text is inserted unsanitized and creates invalid names

- STATUS: CLOSED
- PRIORITY: 90
- TAGS: bug, input, paste

Pasting into an input field looks identical to typing but the stored value differs, so the same text creates a directory when typed and fails with "invalid argument" when pasted. The same failure appears in batch rename.

Cause: every prompt appends raw `tea.KeyMsg.Runes` to its string. A bracketed paste arrives as one KeyMsg with `Paste: true` and can carry CR/LF, tabs, and other control characters. The renderer hides those characters, so the input looks correct while `os.Mkdir`/`os.Rename` receive a name containing `\r` or similar.

Fix: introduce one shared single-line input model that inserts sanitized text. Strip CR/LF and remaining C0/C1 control characters, keep spaces, and never split pasted multi-line text into multiple events. Apply it to every text field: Explorer filter/find/jump/rename/new folder/new file, Settings filter and value edits, Duplicates minimum size, batch rename, batch move, and any other free-text prompt.

Acceptance criteria:
- Pasting text that ends with a newline produces exactly the visible path/name.
- Pasting `foo\r\nbar` into a single-line field yields a usable value, not a hidden control character.
- Typed and pasted values of the same visible text are byte-identical.
- A pasted new-folder name succeeds when the typed name succeeds.
- Tests cover paste into each prompt family and assert the stored value.
- Related: Task(20261214-064516).
