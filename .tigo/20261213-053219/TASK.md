# CLI read-only analysis commands

- STATUS: CLOSED
- PRIORITY: 74
- TAGS: cli, phase1

Expose every analyzer through the CLI, reusing the headless engines.

Commands:
- `overview [PATH]`: totals, type stats, largest files, duplicate summary, temp summary, special directories. Flags for `--top` and the duplicate/temp options that feed the overview.
- `stats [PATH]`: type percentages by count and size, `--sort`.
- `dupes [PATH]`: strategy, rules, scope, minimum size, sample bytes, fuzzy threshold, media fuzzy, cross-extension, media tokens.
- `temp [PATH]`: built-in patterns, user patterns, empty files, empty directories, broken symlinks.
- `special [PATH]`: detected project, cache, and profile directories.
- `size [PATH]`: directory sizes with depth and top limits.
- Rules input: `--rule` grammar where comma means AND and repeated flags mean OR; clause parameters use `size-samples@4096`. `--rules-file` accepts the existing config rule shape. `--rule` overrides `--strategy`; combining the two is an error.
- `dupes --keep POLICY` selects the removal set into `data.selected` without touching files. Policies: newest, oldest, first, last, shortest, longest, shortest-name, longest-name.

Acceptance:
- Human tables and JSON payloads for every command.
- Empty results exit 0 and print a short stderr notice.
- Analyzer options and filter flags are covered by mapping tests.
- Golden JSON tests for duplicates, temp, stats, and overview.
