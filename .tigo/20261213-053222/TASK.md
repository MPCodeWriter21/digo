# CLI batch rename and move with persistent undo

- STATUS: CLOSED
- PRIORITY: 68
- TAGS: cli, phase4

Expose the batch planner and add cross-process undo.

Commands:
- `batch rename PATHS...` with `--regex`, `--replacement`, `--find`, `--replace`, `--prefix`, `--suffix`, numbering flags, and collision policy.
- `batch move PATHS...` with ordered rules, glob or regex matching, destination, create-directories, and collision policy.
- Both print a plan and stop unless `--apply` is given.
- `batch undo [--id ID]`, `batch list`, and `batch prune --keep N`.

Undo storage:
- Add `platform.UserStateDir`.
- Store one JSON journal per applied run under `digo/undo`, mode 0600, with id, command, timestamps, root, and old/new paths.
- Keep the newest 50 journals. `batch undo` uses the newest; `--id` picks a specific run.

Acceptance:
- Plan output marks ok, unchanged, conflict, skip, invalid, unmatched, and overwrite rows.
- Apply writes a journal only after changes run; partial results are recorded.
- Undo round-trips across separate process invocations.
- Tests for conflicts, numbering, move rules, prune limits, and missing journals.
