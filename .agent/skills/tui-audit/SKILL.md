---
name: tui-audit
description: Scans Go source code for TUI accessibility violations.
---

# TUI Audit Skill

This skill provides tools to audit the codebase for Bricks-DS TUI standards compliance.

## Capabilities
- Detect hardcoded ANSI escape codes outside `pkg/tokens` and `internal/ansi`.
- Detect direct usage of `fmt.Print` / `fmt.Println` to stdout (instead of `fmt.Fprint(os.Stderr)` for UI).

## Usage
Run the audit script to generate a JSON report of violations:

```bash
go run .agent/skills/tui-audit/scripts/audit.go
```

## Output
The script exits with status 1 if it finds a `CRITICAL` violation or cannot read a file. `WARNING` does not fail the run.

It outputs a JSON array of violations:
```json
[
  {
    "file": "path/to/file.go",
    "line": 10,
    "severity": "CRITICAL",
    "message": "Hardcoded ANSI detected"
  }
]
```
