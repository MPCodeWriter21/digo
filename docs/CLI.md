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
| `overview`, `stats`, `dupes`, `temp`, `special`, `size` | Available |
| `ls`, `tree`, `search`, `info`, `system` | Available |
| `themes list`, `themes show` | Available |
| `mkdir`, `touch`, `rename`, `copy`, `move`, `delete` | Available |
| `dupes --keep ... --apply` | Available |
| `batch rename`, `batch move` | Available |
| `batch undo`, `batch redo`, `batch list`, `batch prune` | Available |
| `config show`, `config path`, `config validate`, `config get`, `config set`, `config edit` | Available |
| `open`, `reveal`, `edit`, `shell`, `clip` | Available |
| `trash list`, `trash restore`, `trash empty` | Available |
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
that does not exist is an error. `config set` and `config edit` create the user
config file when the normal search finds no file.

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

## Compatibility

`digo.cli/v1` is additive only. Within `v1` we may add fields, commands, and
flags, and a new command may add a new `data` shape. We do not rename, retype,
or remove an existing field. A change that does either requires
`digo.cli/v2`.

- Command names, flag names, and exit codes are stable.
- New flags default to the previous behavior.
- `errors` entries gain new `op` values; consumers should tolerate unknown
  values.
- Consumers should ignore unknown JSON fields.
- Human tables may change layout without notice. Parse `--json` for scripts.


## Analysis commands

All analysis commands take at most one path. Without a path they scan the
working directory. `--from FILE|-` and `--null` supply that one root from a
path list or a JSON envelope.

| Command | Output |
| --- | --- |
| `overview [PATH]` | Totals, file types, largest files, duplicate and temp summaries, special directories. `--top` limits each list. |
| `stats [PATH]` | File types with count and size percentages. `--sort size\|count\|name`, default `size`. |
| `dupes [PATH]` | Duplicate files, directory trees, or both. |
| `temp [PATH]` | Temp patterns, empty files, empty directories, broken symlinks. `--pattern` adds a pattern; `--no-builtin-patterns` disables the defaults. |
| `special [PATH]` | Detected project, cache, and profile directories. `--top` limits the list. |
| `size [PATH]` | Total size of each directory below the root. `--top` defaults to `20`; zero shows every directory. |

`overview` and `dupes` accept the duplicate options:

| Flag | Meaning |
| --- | --- |
| `--strategy NAME` | `size-samples`, `full-hash`, `full-bytes`, `name`, `media-name`, or `media-name-fuzzy`. |
| `--scope files\|directories\|both` | Compare files, directory trees, or both. |
| `--min-size SIZE` | Ignore duplicate candidates smaller than `SIZE`. |
| `--sample-bytes SIZE` | Bytes sampled at each end by `size-samples`. |
| `--fuzzy-threshold N` | Minimum media-title similarity, `0` to `1`. |
| `--media-fuzzy` | Group similar media titles. |
| `--cross-extension` | Match media titles across container extensions. |
| `--media-token TAG` | Extra media release tag. Repeat or comma separate. |
| `--rule EXPR` | Duplicate rule; see the grammar below. Repeat for OR. |
| `--rules-file FILE` | TOML or JSON rule groups; see below. |

### Duplicate rule grammar

Commas join clauses with **AND**. Repeated `--rule` flags join groups with
**OR**. A parameter follows `@`.

```bash
digo -c dupes . --rule "size-samples@4096,full-hash"
digo -c dupes . --rule "media-name-fuzzy@0.9" --rule "name"
```

`size-samples` accepts a byte size. `media-name-fuzzy` accepts a threshold
between `0` and `1`. Other clauses take no parameter.

`--rules-file` accepts the config rule shape (`[[duplicates.rules]]` or
`[[rules]]` with `[[...clauses]]`) as TOML, or the same groups as JSON under
`rules` or `duplicates.rules`. A bare JSON array of groups also works.

`--rule` and `--rules-file` cannot be combined. Either one conflicts with
`--strategy`, because rules replace the single-strategy shortcut.

### Keep policies

`dupes --keep POLICY` selects which copy of each group stays and lists the rest
in `data.selected`. It does not delete anything.

| Policy | Kept copy |
| --- | --- |
| `newest`, `oldest` | Latest or earliest modification time. |
| `first`, `last` | Smallest or largest relative path. |
| `shortest`, `longest` | Shortest or longest relative path. |
| `shortest-name`, `longest-name` | Shortest or longest file name. |

Ties fall back to the relative path, so the result is deterministic.

## Listing and inspection commands

| Command | Output |
| --- | --- |
| `ls [PATH]` | One directory. `--sort name\|size\|modified\|type`, `--reverse`, `--long`, and `--dirs-first`. Hidden entries follow `--hidden`. |
| `tree [PATH]` | Recursive tree. `--directories` hides files; `--depth` limits recursion. |
| `search QUERY [PATH]` | Name search; `--content` also searches inside files. `--limit` caps results, `--max-bytes` skips large files. |
| `info PATH...` | Metadata and a content probe. `--sha256` hashes regular files. `--from` supplies the path list. |
| `system` | Host, CPU, memory, GPU, disk, network, and health. `--section` repeats or comma separates. |
| `themes list` | Registered palettes with their source. |
| `themes show NAME` | One palette's colors. |

`ls`, `tree`, and `search` reuse the Explorer and search code paths, so their
hidden handling, filters, and ordering match the TUI. The global `--include`,
`--exclude`, extension, depth, and hidden flags apply to all three. `info`
reads metadata without following symlinks and reports a broken link as such.
Unreadable paths become non-fatal issues in `errors` and exit `3`.

## Mutation commands

Every mutation accepts `--dry-run`, which prints the plan and changes nothing.
Paths come from arguments or from `--from FILE|-` / `--null`.

| Command | Behavior |
| --- | --- |
| `mkdir PATH...` | Create directories. `--parents` (`-p`) creates missing parents. |
| `touch PATH...` | Create empty files or update modification times. |
| `rename SOURCE NAME` | Rename within the source directory, or move to a full path. |
| `copy SOURCE... DESTINATION` | Copy files or trees. Several sources need a directory destination. |
| `move SOURCE... DESTINATION` | Move files or trees with the same rule. |
| `delete PATH...` | Move paths to the OS trash, or delete permanently. |

`copy`, `move`, and `rename` refuse an existing destination. `--force` (`-f`)
replaces it. The source and destination must differ.

`dupes --keep POLICY --apply` removes the copies selected by the keep policy
through the same delete gate. Without `--apply` it only reports `data.selected`.
`--dry-run` with `--apply` still changes nothing.

Deletion is guarded:

- The filesystem root and an empty path set are refused.
- Trash is the default. A non-TTY run needs `--yes`.
- Permanent deletion needs both `--permanent` and `--yes`.
- A partial failure exits `3`; a fully failed mutation exits `1`.

## Batch commands

`batch rename` and `batch move` print a plan and change nothing unless
`--apply` is present. `--dry-run` wins over `--apply`. Paths come from arguments
or from `--from` / `--null`. The default root is the deepest directory that
contains every selected path; `--root` overrides it.

```bash
digo -c batch rename *.jpg --regex '^IMG_(\d+)' --replacement 'photo-$1' --apply
digo -c batch move *.log --rule '*.log=logs/${name}${ext}' --create-dirs --apply
```

### Rename

| Flag | Meaning |
| --- | --- |
| `--regex EXPR`, `--replacement TEXT` | Regular-expression rename with `$1` groups. |
| `--find TEXT`, `--replace TEXT` | Literal rename. |
| `--prefix TEXT`, `--suffix TEXT` | Add text before the name or extension. |
| `--number` | Add a sequence number. |
| `--number-start N`, `--number-step N`, `--number-padding N` | Number range and zero padding. |
| `--number-position prefix\|suffix` | Put the number first or last. |
| `--policy abort\|skip\|auto-suffix` | Collision policy. |
| `--root PATH` | Root that must contain every selected path. |

### Move

`--rule PATTERN=DESTINATION` repeats in order; the first matching rule wins.
`--kind glob|regex` selects the matcher. The destination supports `${name}`,
`${stem}`, `${base}`, `${ext}`, `${rel}`, `${dir}`, `${date}`, `${year}`,
`${month}`, `${day}`, and regex capture groups as `${1}`. A trailing separator
keeps the original name. `--create-dirs` creates missing parents.
`--policy` accepts `abort`, `skip`, `auto-suffix`, or `overwrite`.

### Undo

Every applied run writes a JSON journal under the OS state directory
(`digo/undo`). The newest 50 are kept. `batch undo` reverses the newest
applied run and marks its journal as undone; `--id` picks one. `batch redo`
applies the newest undone journal again and removes it; `--id` picks one. A
partially failed redo keeps the remaining entries for the next attempt. A new
applied batch deletes the undone journals, so redo never skips a newer change.
`batch list` shows the journals and their status; `batch prune --keep N`
deletes older ones.

## Configuration commands

| Command | Behavior |
| --- | --- |
| `config show` | Print the active configuration as TOML, with defaults filled in. |
| `config path` | Print the resolved read and write paths. |
| `config validate` | Load and validate the active file. |
| `config get KEY` | Print one dotted key, for example `analysis.workers`. |
| `config set KEY VALUE` | Validate and save one dotted key. |
| `config edit` | Open the write path in `$VISUAL` or `$EDITOR`; creates the file first when needed. |

`config set` changes the in-memory configuration, runs the same `Validate` call
as the TUI settings screen, and only then saves through `config.Save`. Booleans,
integers, floats, strings, and string lists are accepted. Anything else needs a
TOML edit.

## System integration

| Command | Behavior |
| --- | --- |
| `open PATH` | Open the path in the desktop's default application. |
| `reveal PATH` | Select the path in the file manager. |
| `edit PATH` | Open the file in `$VISUAL` or `$EDITOR`. |
| `shell [PATH]` | Start the user's shell in the directory, default `.`. |
| `clip PATH...` | Copy newline-joined absolute paths to the clipboard. |

The commands use the same openers as the Explorer. `--json` reports the resolved
program, arguments, directory, and path. The process waits for the program to
exit, so `edit` and `shell` return when the editor or shell closes.

## Trash

| Command | Behavior |
| --- | --- |
| `trash list` | List trashed items newest first with name, deletion time, size, original path, and trashed path. |
| `trash restore NAME...` | Restore named items to their original paths. `--all` selects everything. |
| `trash empty` | Remove every trashed item; needs `--yes` when stdin is not a terminal. |

`trash restore` matches a trash name or the base name of the original path. It
creates missing parent directories, refuses an existing target unless `--force`
(`-f`) is set, and refuses the filesystem root. `--to DIR` restores into a
different directory; this is required for items whose original path is unknown.

`trash list` reports the freedesktop `.trashinfo` data on Linux, `$I` metadata
from the Recycle Bin on Windows, and Digo sidecar metadata on macOS. Finder
deletions that Digo did not make have no original path, so restore them with
`--to`.

## Safety rules

- Batch rename and move print a plan and do nothing without `--apply`.
- Every mutation supports `--dry-run` where it can be previewed.
- Delete uses the OS trash by default. A non-TTY run needs `--yes`.
- Permanent deletion needs both `--permanent` and `--yes`.
- The filesystem root and empty selections are refused.
- Batch undo journals are stored under the OS state directory and keep the
  newest 50 runs.
- `trash restore` refuses the filesystem root and an existing target unless
  `--force` is set.
- `trash empty` needs `--yes` when stdin is not a terminal.

## Pipeline recipes

Paths flow between commands through `--from` and `--null`:

```bash
# Delete every duplicate copy the keep policy rejects.
digo -c dupes . --keep oldest --json \
  | digo -c delete --from - --yes

# Copy the largest files somewhere else.
digo -c ls . --long --sort size --json \
  | jq -r '.data.entries[] | select(.size > 1048576) | .path' \
  | digo -c copy --from - /backup

# Names with spaces are safe with NUL-separated input.
digo -c search cache . --json \
  | jq -j '.data.matches[] | .path, "\u0000"' \
  | digo -c delete --null --yes
```

`--from -` accepts the whole envelope from the previous command, or a bare JSON
string array, or newline-separated paths. `--null` reads NUL-separated paths.

## Examples

```bash
digo -c version
digo -c version --json
digo -c overview .
digo -c dupes . --min-size 1MiB --keep oldest
digo -c dupes . --rule "size-samples@4096,full-hash" --json
digo -c temp . --pattern "*.tmp"
digo -c size . --top 10
digo -c ls . --long --sort size
digo -c tree . --directories --depth 2
digo -c search TODO . --content --limit 20
digo -c info go.mod --sha256
digo -c system --section host,cpu,memory
digo -c themes list --json
digo -c mkdir -p build/logs
digo -c copy build/app build/app.bak
digo -c move app.exe dist/ --dry-run
digo -c delete tmp/cache --yes
digo -c delete secret.txt --permanent --yes
digo -c dupes . --keep oldest --apply --dry-run
digo -c batch rename *.txt --prefix "draft-" --apply
digo -c batch move *.log --rule "*.log=logs/${name}${ext}" --create-dirs --apply
digo -c batch list --json
digo -c batch undo
digo -c batch redo
digo -c config path
digo -c config set analysis.workers 4
digo -c config validate --json
digo -c open report.pdf
digo -c reveal report.pdf
digo -c edit notes.txt
digo -c shell src
digo -c clip src/main.go README.md
digo -c trash list
digo -c trash restore report.pdf
digo -c trash restore --to recovered --all
digo -c trash empty --yes
digo -c completion bash > digo-completion.bash
```
