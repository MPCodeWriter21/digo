# Undo is one-way; add redo for batch rename and move

- STATUS: CLOSED
- PRIORITY: 75
- TAGS: feature, undo, ui

The Explorer keeps the last applied batch rename or move and restores it with u, then drops it. Pressing u again reports "No batch operation to undo", so an accidental undo cannot be reversed.

Add a redo stack in the TUI:
- Undo pushes the reversed result onto a redo stack; redo re-applies it in order.
- Redo is available only while nothing new has been applied; any new batch apply or delete clears the redo stack.
- Both operations are reported in the status line with counts and the next key, and partial failures keep the remaining entries recoverable.
- Add an Explorer keymap action, default `ctrl+r`, documented in docs/KEYBINDINGS.md and shown in help and the context menu next to Undo.
- Add batch.Result.Redo and batch.MoveResult.Redo beside the existing Undo methods, sharing the overwrite/conflict guards, with tests for round trips and for redo after a partial failure.

Open question: whether the CLI `batch undo` also needs a matching `batch redo` backed by the journal. The TUI scope above does not depend on it.

Acceptance criteria:
- Rename A->B, undo, redo leaves B and the status says so.
- Move A->dir, undo, redo leaves the file in dir.
- A new apply after an undo clears redo and redo reports that clearly.
- Redo refuses to overwrite a path that reappeared and reports which entries failed.
- Tests cover rename and move round trips, stack clearing, and partial-failure messages.
