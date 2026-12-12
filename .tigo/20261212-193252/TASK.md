# Add pointer hover feedback across the TUI

- STATUS: CLOSED
- PRIORITY: 72
- TAGS: ui, mouse, ux

The router dropped every pointer motion event, so hovering a row, chip, tab, or context-menu item gave no feedback. The terminal also only reported motion while a button was pressed.\n\nChanges:\n- Enable all-motion mouse reporting and forward motion events to the active screen with a Motion flag.\n- Deduplicate repeated cells in the router so a still pointer never repaints.\n- Tint hovered list rows in the Explorer, Overview, Duplicates, Temp files, Statistics, and Settings with palette.Selected, never overriding the cursor or a multi-selection.\n- Highlight action chips and the Explorer navigation row, the tab under the pointer, and context-menu rows.\n- Add router and screen tests, plus documentation.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
