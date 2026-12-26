# Bricks-DS

Bricks-DS is a Design System for Terminal User Interfaces (TUI) written in Go. It provides a standardized set of reusable components and a token-based theming system to build consistent and beautiful CLI applications.

![The bricks-ds demo: a pretend deployment using all seven components](docs/demo.gif)

Built on [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) and [Lip Gloss v2](https://github.com/charmbracelet/lipgloss), each interactive or animated component provides both an embeddable `tea.Model` (`NewModel`) and a standalone wrapper (`New`).

## Install

### Go Library (Go 1.26+)

```bash
go get github.com/riggd/bricks-ds@v1.0.0
```

### CLI via `npm` / `npx` (Node.js 18+)

```bash
npx @riggd/bricks-ds
```

## Architecture

The project is structured into three main packages:

*   **`pkg/tokens`**: Defines the design tokens and theming system. It handles color management (including ANSI TrueColor support) and provides a centralized way to manage the look and feel of your TUI.
*   **`pkg/components`**: Contains reusable UI components that adhere to the design system.
*   **`pkg/output`**: Manages output streams, enforcing a clean separation between UI messages (stderr) and raw data output (stdout).

## Key Components

### 1. Token System (`pkg/tokens`)
The token system ensures visual consistency across the application.
*   **Themes**: Supports adaptive `dark` and `light` color themes as well as a monochrome theme.
*   **Colors**: Defines semantic colors like `Primary`, `Secondary`, `Accent`, `Text`, `Success`, `Warning`, and `Error`.
*   **Dynamic Loading**: The `Load(noColor bool)` function automatically loads the monochrome theme when `noColor` is true or the [`NO_COLOR`](https://no-color.org) environment variable is set, and otherwise auto-detects `dark`/`light` mode from `COLORFGBG` (defaulting to `dark`).
*   **Terminal Detection**: `LoadFromTerminal(noColor bool)` also asks the terminal for its background color when `COLORFGBG` is not set, which most terminals leave out. Call it once at startup, before reading input or starting a Bubble Tea program. A terminal that does not answer delays it by up to 2 seconds. Windows terminals are not asked.

### 2. UI Components (`pkg/components`)
*   **Input Select** (`inputselect`): Interactive option list with arrow, vim, and page key navigation (`ErrNoOptions`, `ErrNotTerminal`, `ErrCancelled`).
*   **Spinner** (`spinner`): Thread-safe animated spinner supporting `dots`, `line`, `minidots`, and `pulse` variants.
*   **Text Input** (`textinput`): Single-line text prompt with placeholder, default value, character limit, password masking, and validation.
*   **Confirm** (`confirm`): Boolean yes/no confirmation prompt with customizable labels and `y`/`n`/`Tab`/arrow/vim shortcuts.
*   **Progress** (`progress`): Animated Bubble Tea v2 progress bar and thread-safe standalone `Bar` with solid fill and custom fill characters.
*   **Table** (`table`): Static table rendering and interactive row selection with theme-aware styling.
*   **Badge** (`badge`): Semantic status badge (`default`, `primary`, `accent`, `success`, `warning`, `error`) with optional prefix and compact mode.

All interactive components return the same errors, defined in `pkg/components`, when the user cancels or stdin or stderr is not a terminal:

```go
if errors.Is(err, components.ErrCancelled) {
    os.Exit(130)
}
```

### 3. Output Manager (`pkg/output`)
The `Manager` handles printing to the terminal.
*   `PrintUI(msg string)`: Prints formatted UI messages to `stderr`. Colors are reduced to what the terminal supports and removed when `stderr` is piped (set `CLICOLOR_FORCE=1` to keep them). Use it to print `Render()` and `Colorize()` results.
*   `PrintData(data []byte) error`: Prints raw data to `stdout`, making it easy to pipe output to other tools. Returns an error if the write fails.
*   `NewManager` accepts `WithStdout` and `WithStderr` to write elsewhere, for example in tests.

## CLI Usage

The project includes a CLI tool that demonstrates the design system. On a terminal it walks through a pretend deployment that uses all seven components, then writes your answers to stdout as JSON. When stdin or stderr is redirected, it prints the theme colors and exits.

```bash
npx @riggd/bricks-ds > answers.json
```

```bash
# Run the CLI (auto-detects dark/light mode)
go run ./cmd/bricks-ds

# Explicitly choose dark or light mode
go run ./cmd/bricks-ds --mode light
go run ./cmd/bricks-ds --mode dark

# Run in monochrome mode
go run ./cmd/bricks-ds --no-color
NO_COLOR=1 go run ./cmd/bricks-ds
```

## Example Usage

```go
package main

import (
    "fmt"
    "github.com/riggd/bricks-ds/pkg/output"
    "github.com/riggd/bricks-ds/pkg/tokens"
    "github.com/riggd/bricks-ds/pkg/components/inputselect"
)

func main() {
    // 1. Load Theme
    theme := tokens.LoadFromTerminal(false) // false for colored output

    // 2. Initialize Output Manager
    mgr := output.NewManager()
    mgr.PrintUI("Welcome to Bricks-DS")

    // 3. Use a Component
    sel := inputselect.New(theme, "Choose an option:", []string{"Yes", "No", "Maybe"})
    choice, err := sel.Run()
    if err != nil {
        panic(err)
    }

    mgr.PrintUI(fmt.Sprintf("You chose: %s", choice))
}
```

## Embedding in a Bubble Tea App

[`examples/compose`](examples/compose/main.go) is a runnable program that embeds a selector and a spinner in one parent model:

```bash
go run ./examples/compose
```

Each `NewModel` returns a `tea.Model`. Forward messages to it and handle the `DoneMsg` or `CancelledMsg` it sends when the user finishes. Components never quit your program themselves.

```go
func (m app) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case confirm.DoneMsg:
        m.deploy = msg.Value
        return m, startDeploy
    case confirm.CancelledMsg:
        return m, tea.Quit
    }
    updated, cmd := m.confirm.Update(msg)
    m.confirm = updated.(confirm.Model)
    return m, cmd
}
```

## Development

```bash
go test -race ./...
go run ./.agent/skills/tui-audit/scripts   # check TUI standards
```

## Contributing & Changelog

See [CONTRIBUTING.md](CONTRIBUTING.md) for development guidelines and [CHANGELOG.md](CHANGELOG.md) for release notes.

## License

[MIT](LICENSE)
