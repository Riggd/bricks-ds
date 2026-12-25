# Bricks-DS

Bricks-DS is a Design System for Terminal User Interfaces (TUI) written in Go. It provides a standardized set of reusable components and a token-based theming system to build consistent and beautiful CLI applications.

![Selecting an option, then a spinner](docs/demo.gif)

> **Status: alpha.** The API will change before 1.0. Version 0.2 moves the components onto [Bubble Tea v2](https://github.com/charmbracelet/bubbletea).

## Install

Requires Go 1.24 or later.

```bash
go get github.com/riggd/bricks-ds@main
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

### 2. UI Components (`pkg/components`)
*   **Input Select** (`input_select`): An interactive list allowing users to select an option using keyboard navigation. `Run` returns `ErrNoOptions`, `ErrNotTerminal` (for example, piped stdin) or `ErrCancelled` (Ctrl+C) when no choice is made.
*   **Spinner**: A visual indicator for long-running processes. It supports multiple animations (dots, line, pulse, etc.) and is thread-safe.

### 3. Output Manager (`pkg/output`)
The `Manager` handles printing to the terminal.
*   `PrintUI(msg string)`: Prints formatted UI messages to `stderr`.
*   `PrintData(data []byte)`: Prints raw data to `stdout`, making it easy to pipe output to other tools.

## CLI Usage

The project includes a CLI tool that demonstrates the design system.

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
    "github.com/riggd/bricks-ds/pkg/components/input_select"
)

func main() {
    // 1. Load Theme
    theme := tokens.Load(false) // false for colored output

    // 2. Initialize Output Manager
    mgr := output.NewManager()
    mgr.PrintUI("Welcome to Bricks-DS")

    // 3. Use a Component
    sel := input_select.New(theme, "Choose an option:", []string{"Yes", "No", "Maybe"})
    choice, err := sel.Run()
    if err != nil {
        panic(err)
    }

    mgr.PrintUI(fmt.Sprintf("You chose: %s", choice))
}
```

## Development

```bash
go test -race ./...
go run ./.agent/skills/tui-audit/scripts   # check TUI standards
```

## License

[MIT](LICENSE)
