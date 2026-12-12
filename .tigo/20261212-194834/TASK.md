# Share a grouped context menu across all list tabs

- STATUS: CLOSED
- PRIORITY: 74
- TAGS: ui, mouse, ux

Only the Explorer had a right-click menu, and it was a flat list built inside the Explorer. The other list tabs had no pointer commands at all.\n\nChanges:\n- Add one ContextMenu component: section groups with separators, right-aligned shortcut hints, a target title, disabled items skipped by the cursor, danger styling for Delete, and edge-aware placement that flips and clamps.\n- Drive it from the keyboard (j/k, g/G, enter, esc/q) and the pointer (hover moves the highlight, click runs an item, outside click or right click closes).\n- Migrate the Explorer to the shared component and keep its navigation, clipboard, and create actions.\n- Add menus to the Overview, Duplicate finder, Temp files, and Statistics tabs, with per-tab actions and disabled states.\n- Right-clicking a row selects that row before the menu opens.\n- Add tests and documentation.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
