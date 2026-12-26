# Changelog

All notable changes to Bricks-DS are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added
- `bricks-ds` runs an interactive demo of all seven components when used on a terminal, and writes the answers to stdout as JSON.
- `examples/compose`: a selector and a spinner embedded in one Bubble Tea program.

### Fixed
- The progress example no longer quits before its bar reaches 100%.

## [1.0.0] - 2026-12-26

### Added
- Five new Bubble Tea v2 components in `pkg/components/*` (each providing both an embeddable `tea.Model` and a standalone wrapper):
  - `textinput`: Single-line text input with placeholder, default value, char limit, password masking, and validation.
  - `confirm`: Interactive yes/no confirmation prompt with customizable labels and keyboard shortcuts (`y`/`n`, `Tab`, arrow/vim keys).
  - `progress`: Animated Bubble Tea v2 progress bar model and thread-safe standalone `Bar` with solid fill, custom characters, and spring options.
  - `table`: Static rendering and interactive row-selection table with theme-aware styling and defensive row/column copies.
  - `badge`: Semantic status badge (`default`, `primary`, `accent`, `success`, `warning`, `error`) with optional prefix and compact/padded layout.
- Consistent `Prompt()` accessors on `confirm.Confirm` and `inputselect.Selector`, and thread-safe `Message()` accessor on `spinner.Spinner`.
- GoReleaser GitHub Actions release workflow (`.github/workflows/release.yml`) for `v*` tags.
- `tokens.LoadFromTerminal` and `tokens.QueryMode` detect dark and light terminals by asking for the background color. `bricks-ds --mode auto` uses this too. Not supported on Windows.
- `bricks-ds --version`.
- npm installer: support for HTTPS proxies through npm's `https-proxy` and `noproxy` settings or `HTTPS_PROXY` and `NO_PROXY`.
- `spinner.Spinner.SetMessage` changes the message of a running spinner.
- `inputselect`: `PgUp`, `PgDn`, `Home`, and `End` keys.
- `inputselect.WithSelected()` option to preselect an option.
- `output.WithStdout` and `output.WithStderr` options for `output.NewManager`.
- `components.ErrCancelled` and `components.ErrNotTerminal` in the new `pkg/components` package. The errors of each component package are now the same values, so one `errors.Is` check covers all of them.
- `spinner.WithoutSignalHandler()` option for programs that stop the spinner from their own signal handler.
- `CHANGELOG.md` and `CONTRIBUTING.md` ahead of `v1.0.0`.

### Changed
- **Breaking:** embedded `confirm`, `inputselect`, `textinput`, and `table` models no longer quit the program when the user finishes. They send `DoneMsg` or `CancelledMsg` for the parent to handle. Standalone `Run()` is unchanged.
- **Breaking:** renamed the packages `input_select` to `inputselect` and `text_input` to `textinput`, and `spinner.SpinnerVariant` to `spinner.Variant`.
- **Breaking:** `table.Column`, `table.Row`, and the new `textinput.EchoMode` are defined by Bricks-DS instead of being Bubbles types. Pass `textinput.EchoPassword` and similar to `WithEchoMode`.
- **Breaking:** `pkg/testutil` moved to `internal/testutil`, so it is no longer part of the public API.
- `output.Manager.PrintData` returns an error if the data cannot be written.
- Prepared public APIs across `pkg/tokens`, `pkg/components/*`, and `pkg/output` for `v1.0.0` stability and removed the alpha status notice from `README.md`.
- `table`: interactive tables are two columns wider to fit the selection marker, and static `Table.Render()` output no longer styles the first row as selected.
- Dark `Primary` and `Error` and light `Warning` are slightly adjusted, so that all colors reach a contrast of 4.5:1 on common dark and light backgrounds.
- `inputselect`: options are no longer separated by blank lines.

### Fixed
- `tokens`: the dark `Error` color now shows red instead of grey on 256-color terminals.
- `bricks-ds`: errors are printed once and without the full usage text, unknown arguments are rejected, and `SIGTERM` exits with 143 instead of being reported as `SIGINT`.
- Interactive components return `ErrNotTerminal` when stderr is redirected, instead of waiting for input on an invisible prompt.
- `progress.Bar`: on narrow terminals, the bar and label are shortened to fit on one line instead of leaving part of every update behind.
- npm installer: redirects from HTTPS to plain HTTP are refused, since they allowed the binary and its checksum to be replaced in transit.
- `inputselect` and `table`: long lists now scroll to fit the terminal height instead of pushing the selection off screen. Embedded models do this when they receive a `tea.WindowSizeMsg`.
- `spinner`: `SIGINT` (Ctrl+C) and `SIGTERM` no longer leave the terminal cursor hidden. The signal is sent again after cleanup, so programs with their own handler receive it twice unless they use `WithoutSignalHandler()`. Windows is unchanged.
- `tokens`: `Theme.Colorize` supports `#RGB` colors and leaves text uncolored if the color is invalid, instead of printing it in black.
- `output.Manager.PrintUI`, `progress.Bar`, and `spinner.Spinner` no longer write color codes when output is piped, and use only the colors the terminal supports. Set `CLICOLOR_FORCE=1` to keep colors in piped output.
- `inputselect`: long options wrap instead of being cut off at the terminal edge.
- `inputselect` and `confirm`: long prompts wrap instead of being cut off at the terminal edge.
- `textinput`: long values now scroll to stay visible, and long prompts and validation errors wrap, instead of being cut off at the terminal edge. `WithWidth` is capped to the terminal width.
- `table`: the selected row is now marked with `>` in every mode, including `NO_COLOR`, and its highlight color covers the whole row.

## [0.2.0] - 2026-12-25

### Added
- Adaptive dark/light mode auto-detection via `COLORFGBG` (`pkg/tokens/detect.go`) and `--mode` CLI flag (`auto`, `dark`, `light`).
- Bubble Tea v2 (`charm.land/bubbletea/v2`), Lip Gloss v2 (`charm.land/lipgloss/v2`), and Bubbles v2 (`charm.land/bubbles/v2`) integration and conventions (`docs/BUBBLETEA_V2_CONVENTIONS.md`).
- Bubble Tea v2 test helpers in `pkg/testutil/bubbletea.go`.
- Cross-platform `npm` wrapper binary installer (`npm/install.js`), CLI shim (`npm/cli.js`), GoReleaser config (`.goreleaser.yml`), and installer tests (`npm/install.test.js`).

### Changed
- Migrated `pkg/components/input_select` and `pkg/components/spinner` to Bubble Tea v2 with dual `tea.Model` + standalone wrapper APIs.
- Updated `.agent/skills/create-component/` scaffolding templates to generate Bubble Tea v2 components by default.

### Fixed
- Wrote `pkg/components/input_select/examples/main.go` UI confirmation output to `os.Stderr` to satisfy `tui-audit`.
