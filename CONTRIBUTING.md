# Contributing to Bricks-DS

Thank you for your interest in contributing to Bricks-DS!

## Prerequisites

- **Go 1.26+**
- **Node.js 18+** (for `npm` wrapper tests)
- **[golangci-lint](https://golangci-lint.run) 2.14.0** (the version CI uses)

## Project Structure

- `pkg/tokens`: Semantic design tokens, adaptive dark/light mode detection, and `NO_COLOR` / monochrome support.
- `pkg/output`: Output stream manager separating `stderr` (UI) from `stdout` (machine-readable data).
- `pkg/components/*`: Reusable TUI components (`badge`, `confirm`, `inputselect`, `progress`, `spinner`, `table`, `textinput`).
- `internal/testutil`: Bubble Tea v2 and terminal harness testing helpers.
- `cmd/bricks-ds`: Reference CLI entrypoint.
- `npm/`: Cross-platform `npm` binary wrapper and installer tests.

## TUI Standards

All contributions must adhere to [`.agent/rules/tui-standards.md`](.agent/rules/tui-standards.md) and [`docs/BUBBLETEA_V2_CONVENTIONS.md`](docs/BUBBLETEA_V2_CONVENTIONS.md):

1. **Stream separation:** Write all UI, prompts, spinners, and logs to `os.Stderr` (or via `pkg/output.Manager.PrintUI`). Reserve `os.Stdout` strictly for machine-readable data (`PrintData`).
2. **Color & accessibility:** Respect `NO_COLOR` and explicit `--no-color` / `--no-color=false` overrides. Gate all Lip Gloss color styles on `theme.IsColor` and never hardcode ANSI escape codes outside `pkg/tokens` or `internal/ansi`.
3. **Exit codes:** Return `0` on success, `1` on general errors, and `130` on `SIGINT` / `Ctrl+C` (restoring the terminal cursor cleanly).
4. **Dual API pattern:** Interactive/animated components expose both an embeddable Bubble Tea v2 `tea.Model` (`NewModel(...)`) and a standalone wrapper (`New(...)`).

## Scaffolding a New Component

Use the component generator script to scaffold a Bubble Tea v2 component, tests, and example:

```bash
./.agent/skills/create-component/scripts/create.sh <component_name>
```

## Running Tests & Checks

Run the full verification suite before opening a pull request:

```bash
go vet ./...
go test -race ./...
test -z "$(gofmt -l .)"
golangci-lint run ./... ./.agent/skills/tui-audit/scripts
go test ./.agent/skills/tui-audit/scripts
go run ./.agent/skills/tui-audit/scripts
node --test npm/install.test.js
```

## Pull Request Checklist

- [ ] All Go tests pass with `-race` and `go vet ./...` reports no issues.
- [ ] Code is formatted with `gofmt` and `golangci-lint` reports no issues.
- [ ] `go run ./.agent/skills/tui-audit/scripts` reports `0` critical violations and `0` warnings.
- [ ] New or updated components include unit tests and a runnable example in `examples/main.go`.
- [ ] User-visible TUI changes include visual verification details or screenshots across `dark`, `light`, and `--no-color` modes when applicable.

## Releasing

1. Ensure `npm/package.json` `"version"` matches the release version (without the `v` prefix) and `CHANGELOG.md` is updated.
2. Tag and push the release (e.g., `git tag v1.0.0 && git push origin v1.0.0`). [`.github/workflows/release.yml`](.github/workflows/release.yml) runs GoReleaser to publish platform archives and `checksums.txt` to GitHub Releases.
3. Once the GitHub Release is published, publish the `npm` wrapper package:

```bash
cd npm && npm test && npm publish --access public
```
