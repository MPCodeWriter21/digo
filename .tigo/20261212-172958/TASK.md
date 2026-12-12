# Add word-wrap and line-number options to the file preview

- STATUS: CLOSED
- PRIORITY: 60
- TAGS: ui, explorer

The Explorer preview panel needs two independent display options, both disabled by default:

- `ui.preview_word_wrap` (bool, default `false`): when on, long preview lines wrap to the panel width; when off, they are truncated at the edge. Scrolling stays row-based.
- `ui.preview_line_numbers` (bool, default `false`): when on, text previews show a gutter with source line numbers. Wrapped continuation rows leave the gutter blank.

Both options are editable from the Settings screen and applied on configuration reload. Binary and directory previews are unchanged. Docs and CHANGELOG must mention the defaults and the truncated default behavior.

Acceptance: defaults false; toggles change the rendered panel; line numbers align with the source lines; tests, gofmt, vet, golangci-lint, and cross builds pass.
