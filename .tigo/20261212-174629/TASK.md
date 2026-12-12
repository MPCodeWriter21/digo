# Apply saved Settings values to open screens without a restart

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: ui, settings

Saving the Settings form emits `SettingsSaved`, but the router only handled the external-reload event, so the running screens kept the old configuration until a restart. Preview toggles such as `ui.preview_line_numbers` and `ui.preview_word_wrap` were especially affected: changing them and pressing `s` had no visible effect.\n\nWork:\n- Emit the rebuilt keymap with `SettingsSaved` and route the event through the same apply path as `SettingsReloaded`.\n- Keep the apply subset: screen options, preview width/wrap/line numbers/visibility/byte cap, terminal mode, theme, and keymap. Values fixed at construction such as scan roots and start screen stay on the next start.\n- Cover the saved live-apply path with a router test and extend the existing reload test to assert the preview options.\n- Update `docs/CONFIGURATION.md` and `CHANGELOG.md`.\n\nAcceptance: toggling preview options in Settings and pressing `s` changes the open preview without a restart; gofmt, vet, golangci-lint, tests, and cross builds pass.
