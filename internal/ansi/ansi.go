// Package ansi holds the cursor control sequences shared by components.
// Colors belong in pkg/tokens.
package ansi

import "fmt"

const (
	HideCursor = "\x1b[?25l"
	ShowCursor = "\x1b[?25h"
	// ClearLine clears from the cursor to the end of the line.
	ClearLine = "\x1b[K"
)

// CursorUp moves the cursor up n lines.
func CursorUp(n int) string {
	return fmt.Sprintf("\x1b[%dA", n)
}
