# CLI documentation, golden tests, and release hardening

- STATUS: CLOSED
- PRIORITY: 64
- TAGS: cli, phase6

Finish the CLI as a stable script surface.

Scope:
- Complete `docs/CLI.md`: every command, flags, examples, JSON schema, exit codes, safety rules, pipeline recipes, and compatibility policy.
- Update README usage, `docs/ARCHITECTURE.md`, and `CHANGELOG.md`.
- Add golden JSON fixtures for every payload type with normalized temp paths and an injected clock.
- Add table-rendering tests for narrow and wide widths.
- Simulate TTY and non-TTY behavior through injected detectors.
- Add shell completion smoke tests.
- Add cross-platform build checks to the release verification steps.

Acceptance:
- Docs match the implemented flags and output.
- `digo.cli/v1` is documented as additive-only; breaking changes require `v2`.
- gofmt, go vet, golangci-lint, full tests, and Linux/macOS/Windows amd64+arm64 builds pass.
- No release tag until the user asks for one.
