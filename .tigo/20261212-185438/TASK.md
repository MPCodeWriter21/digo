# Refresh the Explorer preview after a mouse click

- STATUS: CLOSED
- PRIORITY: 75
- TAGS: ui, explorer, preview, bug

The Explorer preview panel follows the cursor for keyboard navigation but not for mouse clicks or wheel scrolling. The router calls HandleMouse directly instead of Screen.Update, so the syncPreview step that Update runs after every message never happens on a mouse event.\n\nFix:\n- Rename the current mouse body to an internal handler and wrap it in HandleMouse.\n- After the handler runs, batch syncPreview so a click, double click, or wheel scroll that moves the cursor loads the new preview.\n- Cover clicking a second listing row while the preview is open and assert the panel shows that file.\n\nAcceptance: clicking a row updates the preview; gofmt, vet, golangci-lint, tests, and cross builds pass.
