# Command-line interface

Digo is a TUI by default. Scripts opt in to the command surface with `-c` /
`--cli`:

```bash
digo .                       # open the TUI in the current directory
digo -c version              # run one CLI command
digo -c version --json       # machine-readable output
```

Bare `digo -c` prints the CLI help. A subcommand run without `-c` fails with a
usage error that shows the corrected command.

Command names take precedence over path arguments, so a directory named
`version` must be opened as `digo ./version`.

## Status

The CLI is being built in phases. Only the commands below work today; the rest
of the surface is listed in [Planned commands](#planned-commands).

| Command | Status |
| --- | --- |
| `version` | Available |
| `completion bash\|zsh\|fish\|powershell` | Available, gated by `-c` |

## Shared flags

These flags are accepted by the root command and inherited by every command.

| Flag | Meaning |
| --- | --- |
| `-c`, `--cli` | Run a CLI command instead of the TUI. |
| `--config PATH` | Read this TOML file instead of the normal search. |
| `--no-config` | Ignore config files and use built-in defaults. |
| `--json` | Print one versioned JSON document. |
| `--no-color` | Disable color. `NO_COLOR` is also honored. |
| `--quiet` | Suppress notices and progress. |
| `--progress auto\|on\|off` | Control progress output. The default is `auto`. |
| `--depth N` | Limit directory recursion. Zero is unlimited. |
| `--jobs N` | Scan workers. Zero uses one per CPU. |
| `--min-file-size SIZE` | Skip files smaller than `SIZE`, for example `1MiB`. |
| `--max-file-size SIZE` | Skip files larger than `SIZE`. |
| `--modified-after TIME` | Only include entries modified after `TIME`. |
| `--modified-before TIME` | Only include entries modified before `TIME`. |
| `--include GLOB` | Include glob. Repeat for more patterns. |
| `--exclude GLOB` | Exclude glob. Repeat for more patterns. |
| `--include-ext LIST` | Include extensions, comma separated or repeated. |
| `--exclude-ext LIST` | Exclude extensions, comma separated or repeated. |
| `--follow-links` | Follow symbolic links while scanning. |
| `--hidden` | Include hidden entries in listings. |
| `--from FILE\|-` | Read paths or a JSON envelope. `-` reads stdin. |
| `--null` | Read NUL-separated paths from stdin. |

`TIME` accepts RFC3339 or `YYYY-MM-DD`. `SIZE` accepts bytes or a suffix such
as `k`, `MiB`, or `GB`.

Explicit include and exclude flags replace the matching rules from the config
file. Other flags override the loaded value only when they are given.

## Configuration

The CLI uses the same search as the TUI:

1. `--config PATH` when given.
2. `.digo.toml` in the scanned directory.
3. The user config under the OS config directory.
4. Built-in defaults.

`--config` and `--no-config` cannot be combined. An explicit `--config` path
that does not exist is an error.

## Output

Human output is an aligned table on stdout. Notices, warnings, and progress go
to stderr. Color is used only when stdout is a terminal and `NO_COLOR` is not
set.

`--json` prints one document:

```json
{
  "schema": "digo.cli/v1",
  "command": "version",
  "generated_at": "2026-12-13T12:34:56Z",
  "data": {
    "version": "dev",
    "commit": "none",
    "date": "unknown"
  },
  "errors": []
}
```

Contract:

- `schema` is `digo.cli/v1` until a breaking change requires `v2`.
- Fields may be added within `v1`; existing fields do not change meaning.
- Paths are absolute. Sizes are integer bytes. Times are RFC3339 UTC.
- `errors` is always an array. Non-fatal path failures are listed there.
- A fatal error sets `data` to `null` and adds one issue with `"fatal": true`.
- Data arrays are sorted deterministically.

## Exit codes

| Code | Meaning |
| --- | --- |
| `0` | Success. An empty result is still a success. |
| `1` | Runtime error. |
| `2` | Usage error. |
| `3` | Partial failure; results are present but some paths failed. |
| `130` | Interrupted. |

Scripts should inspect the payload for "not found" results; a completed scan
with no matches exits `0`.

## Planned commands

These commands are tracked as separate phases and will appear here as they
land:

```
overview stats dupes temp special size
ls tree search info system themes
mkdir touch rename copy move delete
batch rename move undo list prune
config show path validate get set edit
trash list restore empty
clip open reveal edit shell
```

## Safety rules

- Batch rename and move print a plan and do nothing without `--apply`.
- Every mutation supports `--dry-run` where it can be previewed.
- Delete uses the OS trash by default. A non-TTY run needs `--yes`.
- Permanent deletion needs both `--permanent` and `--yes`.
- The filesystem root and empty selections are refused.
- Batch undo journals are stored under the OS state directory and keep the
  newest 50 runs.

## Examples

```bash
digo -c version
digo -c version --json
digo -c completion bash > digo-completion.bash
```
