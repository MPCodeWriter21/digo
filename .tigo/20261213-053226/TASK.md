# Add a scriptable CLI that matches every TUI feature

- STATUS: CLOSED
- PRIORITY: 78
- TAGS: cli, planning

Digo must expose every headless TUI feature to scripts. The TUI stays the default entry point; CLI mode is opt-in through a flag.

Locked decisions:
- Bare `digo [path]` opens the TUI. CLI commands require `-c` / `--cli`.
- `digo dupes PATH` without `-c` fails with a hint. Bare `digo -c` prints CLI help.
- Human aligned tables are the default. `--json` prints one versioned envelope.
- Batch rename and move print a plan; `--apply` executes.
- Delete uses the trash. A non-TTY run needs `--yes`. Permanent delete needs `--permanent --yes`.
- Paths come from arguments or `--from -` (JSON envelope or newline paths). `--null` reads NUL-separated paths.
- Exit codes: 0 success or empty result, 1 runtime error, 2 usage error, 3 partial failure, 130 interrupted.
- Config search matches the TUI; explicit flags override loaded values.
- Persistent batch undo keeps the newest 50 journals.

Plan phases:
Task(20261213-053217)
Task(20261213-053219)
Task(20261213-053220)
Task(20261213-053221)
Task(20261213-053222)
Task(20261213-053223)
Task(20261213-053225)

Command surface: overview, stats, dupes, temp, special, size, ls, tree, search, info, system, themes, config, clip, open, reveal, edit, shell, mkdir, touch, rename, copy, move, delete, batch rename/move/undo/list/prune, trash list/restore/empty, and completion.

Acceptance: every phase lands with tests, docs, and a clean gofmt, go vet, golangci-lint, go test, and Linux/macOS/Windows cross builds. The output schema is documented as `digo.cli/v1` and changes only additively within that version.
