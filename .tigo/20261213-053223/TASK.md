# CLI config, trash, open, reveal, editor, shell, clipboard, completion

- STATUS: CLOSED
- PRIORITY: 66
- TAGS: cli, phase5

Finish parity for the remaining TUI commands and add trash management.

Commands:
- `config show`, `path`, `validate`, `get`, `set`, and `edit`.
- `open PATH`, `reveal PATH`, `edit PATH`, and `shell [PATH]` using the same OS behavior as the Explorer.
- `clip [PATH...]` copies newline-joined paths to the OS clipboard.
- `completion bash|zsh|fish|powershell`, gated behind `-c`.
- `trash list`, `trash restore`, and `trash empty`.

Refactors:
- Extract the Explorer system opener into `internal/open` and use it from both the TUI and CLI.
- Add trash list/restore/empty backends for the freedesktop spec, macOS Finder trash, and the Windows Recycle Bin.

Acceptance:
- `config set` writes through the same validation and save path as the TUI.
- `open`, `reveal`, `edit`, and `shell` have injectable command runners for tests.
- Trash restore returns items to their original paths and refuses unsafe targets.
- Platform-specific tests or build-tagged stubs cover all three OS families.
