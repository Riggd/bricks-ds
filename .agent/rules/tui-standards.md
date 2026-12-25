# TUI Standards & Rules

## Output Streams
- **Stdout (Standard Output):** STRICTLY reserved for machine-readable data (JSON, YAML, CSV) or the final result of a command.
- **Stderr (Standard Error):** Used for ALL user interface elements, logs, progress bars, and prompts.
- **Rule:** Never print UI elements to stdout.

## Color & Accessibility
- **NO_COLOR:** The application MUST respect the `NO_COLOR` environment variable.
- **Flag Override:** An explicit `--no-color` flag (including `--no-color=false`) takes precedence over environment variables.
- **Hardcoded ANSI:** NEVER hardcode ANSI escape codes (`\x1b[...]`). Use the approved `tokens` package for color, `internal/ansi` for cursor control, or a library that handles `NO_COLOR` automatically.

## Exit Codes
- `0`: Success
- `1`: General Error
- `130`: Terminated by Signal (SIGINT/Ctrl+C) - Ensure cursor is restored.

## File Structure
- `pkg/tokens`: Single source of truth for colors/styles.
- `internal/ansi`: Cursor control sequences used by components.
- `pkg/components`: reusable UI molecules.
