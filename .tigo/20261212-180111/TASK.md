# Reveal an analysis selection in the Explorer tab

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: ui, explorer, analysis

The Overview, Duplicate finder, and Temp files tabs can show a focused path in the desktop file manager with `o`, but there is no way to jump to the same item inside Digo. Add a configurable action that switches to the Explorer tab and selects the item.

Behavior:
- New per-screen action `reveal_in_explorer`, default `ctrl+o`, in `[keys.overview]`, `[keys.duplicates]`, and `[keys.temp]`.
- Overview: reveal the file or special directory behind the focused report row. Rows without a path report that there is nothing to show.
- Duplicates: reveal the focused file or the focused directory copy root.
- Temp files: reveal the focused item.
- The Explorer opens the item's parent directory, puts the cursor on the item, clears the name filter and any search, dismisses transient dialogs and the file info panel, and detaches a focused terminal so the listing accepts keys.
- A new `RevealInExplorer` message and `ExplorerLocator` interface connect the tabs through the router; the router switches the active tab.
- Help popups, footer hints, `docs/KEYBINDINGS.md`, `docs/OVERVIEW.md`, `docs/TEMP_FILES.md`, and `CHANGELOG.md` document the action.

Acceptance: all three tabs emit the request for the focused item; the router switches tabs; the Explorer focuses the path; gofmt, vet, golangci-lint, tests, and cross builds pass.
