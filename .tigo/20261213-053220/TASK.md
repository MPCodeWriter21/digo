# CLI listing, search, info, system, and themes commands

- STATUS: CLOSED
- PRIORITY: 72
- TAGS: cli, phase2

Add the read-only commands that map to the Explorer, Info, System, and Themes screens.

Commands:
- `ls [PATH]`: hidden handling, `--long`, sort by name/size/modified/type, reverse and directories-first.
- `tree [PATH]`: recursive tree with depth, hidden, and directories-only options.
- `search QUERY [PATH]`: name and content modes, result limit, max file bytes, include/exclude filters.
- `info PATH...`: metadata, content probe, optional SHA-256, JSON and table output.
- `system`: host, CPU, memory, GPU, disks, networks, and health; optional section filter.
- `themes list` and `themes show NAME`: registered and user palettes.

Acceptance:
- Reuse `internal/explorer`, `internal/search`, `internal/info`, `internal/system`, and `internal/ui/theme`; do not duplicate listing or probing logic.
- Deterministic ordering and stable JSON.
- Tests for symlinks, hidden entries, binary content, content limits, and unknown themes.
