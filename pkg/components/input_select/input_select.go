package input_select

import (
	"fmt"
	"io"
	"os"

	"bricks-ds/pkg/tokens"

	"golang.org/x/term"
)

// Selector allows users to choose from a list of options
type Selector struct {
	theme      tokens.Theme
	prompt     string
	options    []string
	selected   int
	in         io.Reader
	out        io.Writer
	makeRaw    func(fd int) (*term.State, error)
	restoreRaw func(fd int, state *term.State) error
}

// New creates a new selector component
func New(theme tokens.Theme, prompt string, options []string) *Selector {
	return &Selector{
		theme:    theme,
		prompt:   prompt,
		options:  options,
		in:       os.Stdin,
		out:      os.Stderr,
		makeRaw:  term.MakeRaw,
		restoreRaw: term.Restore,
	}
}

// Run starts the selector interaction and returns the selected option
func (s *Selector) Run() (string, error) {
	// Put terminal in raw mode only if input is a file (TTY)
	var oldState *term.State
	var err error
	var fd int

	// Check if s.in is a file to get FD
	if f, ok := s.in.(*os.File); ok {
		fd = int(f.Fd())
		oldState, err = s.makeRaw(fd)
		if err != nil {
			return "", err
		}
		defer s.restoreRaw(fd, oldState)
	}

	// Hide cursor
	fmt.Fprint(s.out, "\033[?25l")
	defer fmt.Fprint(s.out, "\033[?25h")

	for {
		// Calculate total lines we are checking to move cursor back up
		// Prompt (1) + Options (len) + Spacing (len-1)
		// Actually let's just count as we print to be safe and clear.
		
		// Move cursor to start of line to be safe
		fmt.Fprint(s.out, "\r")
		
		// Print Prompt
		fmt.Fprintf(s.out, "%s\r\n", s.theme.Colorize(s.prompt, s.theme.Primary))
		totalLines := 1

		// Print Options
		for i, opt := range s.options {
			prefix := "  "
			color := s.theme.Text
			if i == s.selected {
				prefix = "> "
				color = s.theme.Primary
			}
			
			// Clear line before printing
			fmt.Fprint(s.out, "\033[K")
			fmt.Fprintf(s.out, "%s%s\r\n", prefix, s.theme.Colorize(opt, color))
			totalLines++

			// Add empty line between options, but not after the last one
			if i < len(s.options)-1 {
				fmt.Fprint(s.out, "\033[K\r\n") // Clear and newline
				totalLines++
			}
		}

		// Read input
		b := make([]byte, 3)
		n, err := s.in.Read(b)
		if err != nil {
			return "", err
		}

		// Handle Input
		if n > 0 {
			// Ctrl+C
			if b[0] == 3 {
				return "", fmt.Errorf("cancelled")
			}
			
			// Enter
			if b[0] == 13 {
				break
			}

			// Arrows (Escape sequences)
			if n == 3 && b[0] == 27 && b[1] == 91 {
				switch b[2] {
				case 65: // Up
					if s.selected > 0 {
						s.selected--
					}
				case 66: // Down
					if s.selected < len(s.options)-1 {
						s.selected++
					}
				}
			}
		}

		// Move cursor back up to redraw
		fmt.Fprintf(s.out, "\033[%dA", totalLines)
	}

	// Final cleanup
    // Move to bottom
    // Recalculate total lines since we broke out of loop
    totalLines := 1 + len(s.options) + (len(s.options) - 1)
    fmt.Fprintf(s.out, "\033[%dB\r\n", totalLines)
    
	return s.options[s.selected], nil
}
