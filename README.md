# Bricks-DS

Bricks-DS is a Design System for Terminal User Interfaces (TUI) written in Go. It provides a standardized set of reusable components and a token-based theming system to build consistent and beautiful CLI applications.

## Architecture

The project is structured into three main packages:

*   **`pkg/tokens`**: Defines the design tokens and theming system. It handles color management (including ANSI TrueColor support) and provides a centralized way to manage the look and feel of your TUI.
*   **`pkg/components`**: Contains reusable UI components that adhere to the design system.
*   **`pkg/output`**: Manages output streams, enforcing a clean separation between UI messages (stderr) and raw data output (stdout).

## Key Components

### 1. Token System (`pkg/tokens`)
The token system ensures visual consistency across the application.
*   **Themes**: Supports both colored and monochrome themes.
*   **Colors**: Defines semantic colors like `Primary`, `Secondary`, `Text`, `Success`, and `Error`.
*   **Dynamic Loading**: The `Load(noColor bool)` function automatically loads the appropriate theme based on user preference.

### 2. UI Components (`pkg/components`)
*   **Input Select** (`input_select`): An interactive list allowing users to select an option using keyboard navigation.
*   **Spinner**: A visual indicator for long-running processes. It supports multiple animations (dots, line, pulse, etc.) and is thread-safe.

### 3. Output Manager (`pkg/output`)
The `Manager` handles printing to the terminal.
*   `PrintUI(msg string)`: Prints formatted UI messages to `stderr`.
*   `PrintData(data []byte)`: Prints raw data to `stdout`, making it easy to pipe output to other tools.

## CLI Usage

The project includes a CLI tool that demonstrates the design system.

```bash
# Run the CLI
go run ./cmd/bricks-ds

# Run in monochrome mode
go run ./cmd/bricks-ds --no-color
```

## Example Usage

```go
package main

import (
    "fmt"
    "bricks-ds/pkg/output"
    "bricks-ds/pkg/tokens"
    "bricks-ds/pkg/components/input_select"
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
