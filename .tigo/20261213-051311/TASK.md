# Make every modal section fully usable with the mouse

- STATUS: CLOSED
- PRIORITY: 74
- TAGS: ui, mouse, ux

Some sections opened with the mouse could only be left with the keyboard. The rules editor and the minimum-size dialog were the worst cases; they ignored the pointer after opening.\n\nChanges:\n- Add action-bar hit testing for full-screen views and centered popups, with exact chip spans.\n- Minimum-size dialog: clickable apply and cancel buttons plus hover.\n- Rule editor: clickable clause rows, double-click parameter editing, and two button rows for add, group, remove, type, AND/OR, parameter, save and scan, reset, and cancel. Wheel moves the clause cursor.\n- Delete, rename, move, and text prompt dialogs: clickable confirm and cancel buttons. Permanent deletion still requires typing delete before its button works.\n- Settings: clickable save, revert, and defaults footer buttons.\n- Add mouse tests and update the keybinding docs and changelog.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
