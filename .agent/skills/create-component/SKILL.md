---
name: create-component
description: scaffolding for a new bricks-ds component
---

# create-component

This skill creates the Bubble Tea v2 boilerplate structure for a new component in `pkg/components`, following `docs/BUBBLETEA_V2_CONVENTIONS.md` and `.agent/rules/tui-standards.md`.

## Usage

To create a new component, run the `create.sh` script with the component name as an argument. Hyphenated or multi-word names (e.g., `status-badge`) are normalized to package/file names without separators (`statusbadge`) and PascalCase struct names (`StatusBadge`).

```bash
./.agent/skills/create-component/scripts/create.sh <component-name>
```

Examples:
```bash
./.agent/skills/create-component/scripts/create.sh button
./.agent/skills/create-component/scripts/create.sh status-badge
```

## What it does

1. Creates specific directories in `pkg/components/<package_name>`:
   - `pkg/components/<package_name>/`
   - `pkg/components/<package_name>/examples/`

2. Generates the following Bubble Tea v2 boilerplate files:
   - `<package_name>.go`:
     - Embeddable `Model` implementing `charm.land/bubbletea/v2` (`Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() tea.View`).
     - Styles with `internal/tui.StyleFor` and `pkg/tokens`, gated on `theme.IsColor` so monochrome themes emit zero ANSI escape sequences.
     - `Model` reports completion with `DoneMsg` / `CancelledMsg` (including `ctrl+c` and `tea.InterruptMsg`) and never quits the program.
     - `Run()` uses `internal/tui.Run`, which quits when the model finishes and returns `ErrCancelled` or `ErrNotTerminal`.
     - Standalone wrapper (`New(...)` / `Run()`) that defaults output to `os.Stderr` (`tea.WithOutput(c.out)`).
   - `<package_name>_test.go`: Unit tests covering `New`/`NewModel`, `Init`/`Update`/`View`, `ctrl+c` cancellation, monochrome no-ANSI verification, and `tea.Program` execution via `internal/testutil`.
   - `export_test.go`: Test-only hooks such as `SetProgramOptions`.
   - `examples/main.go`: Standalone example loading `tokens.LoadFromTerminal(false)`, writing UI only to `os.Stderr` (zero stdout usage), and exiting with code `130` on `ErrCancelled`.

## Verification

After generating and customizing a component, run:

```bash
go test -race ./...
go run ./.agent/skills/tui-audit/scripts
```
