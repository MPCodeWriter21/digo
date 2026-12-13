# Polish the mouse UI: live toggle, hidden chips, icon nav, analyze popup

- STATUS: CLOSED
- PRIORITY: 78
- TAGS: ui, mouse, ux

Follow-up to the hover and context-menu work.\n\nProblems:\n- Turning mouse support off left dead clickable chips on screen ([back], [scan], ...).\n- The setting only took effect after restarting digo.\n- The Explorer navigation labels are uneven and verbose.\n- The Analyze directory popup did not handle pointer clicks or hover.\n\nChanges:\n- Hide the Explorer navigation row and every action chip row while ui.mouse is off.\n- Apply ui.mouse immediately on save: enable or disable terminal mouse reporting at runtime, clear hover state, and rebuild the screen views.\n- Draw one nerd font glyph per Explorer navigation button when ui.nerd_fonts is on. Every button stays three cells wide; plain labels return when nerd fonts are off.\n- Make the Analyze directory popup pointer-aware: hover moves the highlight, a click runs the target, and an outside or right click closes it.\n- Add tests and update the configuration, keybinding, and changelog docs.\n\nAcceptance: gofmt, vet, golangci-lint, tests, and cross builds pass.
