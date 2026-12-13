# Use nerd font icon buttons on every action row

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: ui, ux

Only the Explorer navigation row used nerd font icons, and the icons were wrapped in brackets so the padding looked cramped.\n\nChanges:\n- Add icons for scan, cancel, scope, rules, min size, tree, and order.\n- Swap the action labels for icon buttons on the Overview, Duplicate finder, Temp files, and Statistics rows when ui.nerd_fonts is on.\n- Render icon buttons as two spaces, the glyph, and two spaces, with no brackets. Every icon button is five cells wide.\n- Hit-testing and hover use the same icon rows, so clicks land on the visible button.\n- Add tests and update the docs.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
