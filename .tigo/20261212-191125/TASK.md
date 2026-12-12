# Group and modernize the Settings tab

- STATUS: CLOSED
- PRIORITY: 70
- TAGS: ui, settings, ux

The Settings tab was one flat list of about thirty rows with no grouping, no search, and no sign of unsaved changes. Long lists needed scrolling past unrelated fields and the footer did not show what changed.\n\nChanges:\n- Divide the form into collapsible sections: Interface, Explorer, Analysis, Duplicates, Temp files, Terminal, and Deletion. Group headers render as rows and enter, space, or double click folds them.\n- Add a live filter on / that matches label, key, hint, section, and value. Enter keeps the filter applied, esc clears it. Folded sections are ignored while filtering.\n- Add [ and ] jumps between sections, a pinned header while scrolling inside a section, a bullet on every unsaved field, and an s save (N) count.\n- Render booleans as colored on/off values and route mouse clicks through the visible row list, including group headers.\n- Update the Settings key table, docs, and tests.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
