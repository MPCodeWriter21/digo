# CLI mutation commands with plan-first safety

- STATUS: CLOSED
- PRIORITY: 70
- TAGS: cli, phase3

Add single-target and duplicate-cleanup mutations with the locked safety contract.

Commands:
- `mkdir`, `touch`, `rename`, `copy`, `move`, and `delete`.
- `copy` and `move` refuse overwrites unless explicitly requested.
- `delete` refuses the filesystem root and empty sets. Trash is the default. A non-TTY run needs `--yes`; permanent deletion needs `--permanent --yes`.
- `dupes --keep POLICY --apply` deletes the selected copies through the same trash gate.
- Every mutation supports `--dry-run`.
- Add `--from FILE|-` path ingestion for JSON envelopes and plain path lists, plus `--null` for NUL-separated stdin.

Acceptance:
- No test or command changes files without `--apply` or an explicit mutation command.
- Permanent deletion is blocked without both flags.
- Tests cover root refusal, overwrite refusal, trash versus permanent mode, dry runs, and JSON path ingestion.
- Cross-platform path handling on Linux, macOS, and Windows.
