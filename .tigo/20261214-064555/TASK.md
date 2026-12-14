# Tall popups clip their content and cannot scroll

- STATUS: CLOSED
- PRIORITY: 82
- TAGS: bug, ui, popups

Batch rename and batch move already shrink their preview and truncate to the terminal height, but the result is a cut-off popup: the status line, hints, or action bar fall off the bottom, the preview ends at "... and N more", and there is no way to see the rest. Other tall overlays (file info, delete confirmation, paste conflict, search notices) use the same overlay.Center, which silently drops every line below the terminal height.

Add scrolling to the popup layer instead of relying on each dialog to fit:
- Each scrollable popup keeps an offset, page size, and clamps the offset to its content and current height.
- PageUp/PageDown scroll a page, ctrl+home/ctrl+end jump to the ends, and the mouse wheel scrolls when the popup is under the pointer.
- A scroll indicator (for example "12-31 of 84") appears whenever content is taller than the box.
- The title and the action bar stay pinned; the body scrolls between them.
- The batch rename and batch move previews become fully browsable, with field/rule cursor movement and preview scrolling independent.
- Resizing the terminal re-clamps the offset instead of jumping to the top.

Decide and document the exact keys so they do not collide with each dialog's existing bindings (batch move already uses [ ] and j/k).

Acceptance criteria:
- Every line of batch rename and batch move content is reachable at 24, 40, and 80 rows.
- No line of a popup is lost to overlay.Center without an explicit scroll path.
- The mouse wheel and the keyboard reach the same rows.
- Tests render at short heights and assert that all content is reachable and no footer is cut.
