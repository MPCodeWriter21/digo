# Keep different episodes out of media-name-fuzzy groups

- STATUS: CLOSED
- PRIORITY: 70
- TAGS: analyzer, duplicates

Scanning `D:\tmp\The Eminence in Shadow` with `media-name-fuzzy` grouped different episodes of the same series. Three false groups appeared:

- Season 2 `[DB]Kage no Jitsuryokusha ni Naritakute! 2nd Season_-_01_` through `_12_` (similarity 0.947).
- `NCED` through `NCED 7` (similarity 0.959).
- Two `Kage-Jitsu!` specials with different episode titles (similarity 0.886).

The fuzzy matcher only compared normalized titles and a character-bigram score. Episode numbers and titles are similar enough to cross the 0.85 threshold.

Fix:
- Extract a media identity key per filename: `S01E02`, `1x02`, `Season 2`, `2nd Season`, `Episode 3`, `Part 2`, `NCOP`/`NCED` numbers, and standalone release numbers such as the `03` in `Show - 03 - Title`.
- Normalize leading zeros so `S01E02` and `S1E2` agree.
- Ignore years (1900-2099) and resolution values when collecting standalone numbers, so movie titles keep an empty key.
- Require equal identity keys before a fuzzy title comparison. Exact normalized-title buckets stay unchanged, and the shared rule engine uses the same guard.
- Cover the identity parser and a fuzzy regression with S01E01/S01E02, season-2 trailing numbers, and NCED variants.
- Document the behavior in `docs/ANALYSIS.md` and `docs/CONFIGURATION.md`, and add a `CHANGELOG.md` entry.

Acceptance: rescanning the sample yields 0 exact and 0 fuzzy groups; same-episode typos still group; gofmt, vet, golangci-lint, tests, and cross builds pass.
