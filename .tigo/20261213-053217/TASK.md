# CLI foundation: command tree, -c gate, output contract, exit codes

- STATUS: CLOSED
- PRIORITY: 76
- TAGS: cli, phase0

Build the shared CLI foundation without changing bare `digo [path]`.

Scope:
- Add `internal/cli` with the root command, `Execute`, and a thin `cmd/digo/main.go`.
- Add the persistent `-c` / `--cli` flag. Gate every subcommand: without the flag, print a usage error telling the user to add `-c`. Bare `digo -c` prints CLI help. Bare `digo [path]` still runs the TUI.
- Add shared flags: `--config`, `--no-config`, `--json`, `--no-color`, `--quiet`, `--progress`, `--jobs`, `--depth`, `--min-file-size`, `--max-file-size`, `--modified-after`, `--modified-before`, `--include`, `--exclude`, `--include-ext`, `--exclude-ext`, `--follow-links`, `--hidden`, `--from`, `--null`.
- Resolve config with the same precedence as the TUI: explicit path, project `.digo.toml` in the start directory, user config, then defaults. Build filters and analyzer defaults from the loaded config, then apply explicit flags.
- Add `internal/cli/output`: TTY detection, color policy, progress on stderr only, aligned tables, and the `digo.cli/v1` JSON envelope with `schema`, `command`, `generated_at`, `root`, `data`, and `errors`.
- Add `internal/cli/schema` payload types shared by commands and golden tests.
- Add signal handling through `signal.NotifyContext` and exit-code mapping: 0 success or empty, 1 runtime, 2 usage, 3 partial, 130 interrupted.
- Add `docs/CLI.md` with the invocation model, exit codes, envelope, and flag reference skeleton. Update `CHANGELOG.md`.

Acceptance:
- `digo` and `digo PATH` behave exactly as before.
- `digo -c` prints CLI help, `digo dupes` without `-c` exits 2 with a hint.
- Envelope golden test normalizes paths and uses an injected clock.
- gofmt, go vet, golangci-lint, full tests, and Linux/macOS/Windows builds pass.
