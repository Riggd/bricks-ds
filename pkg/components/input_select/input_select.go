package input_select

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/riggd/bricks-ds/internal/ansi"
	"github.com/riggd/bricks-ds/pkg/tokens"

	"golang.org/x/term"
)

var (
	// ErrNoOptions is returned by Run when the selector has no options.
	ErrNoOptions = errors.New("no options to select from")
	// ErrNotTerminal is returned by Run when input is not an interactive
	// terminal, for example when stdin is piped.
	ErrNotTerminal = errors.New("input is not a terminal")
	// ErrCancelled is returned by Run when the user presses Ctrl+C.
	ErrCancelled = errors.New("cancelled")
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
		theme:      theme,
		prompt:     prompt,
		options:    options,
		in:         os.Stdin,
		out:        os.Stderr,
		makeRaw:    term.MakeRaw,
		restoreRaw: term.Restore,
	}
}

// Run starts the selector interaction and returns the selected option.
// It returns ErrNoOptions, ErrNotTerminal or ErrCancelled when no choice can be made.
func (s *Selector) Run() (string, error) {
	if len(s.options) == 0 {
		return "", ErrNoOptions
	}

	// Put terminal in raw mode only if input is a file (TTY)
	var oldState *term.State
	var err error
	var fd int

	// Check if s.in is a file to get FD
	if f, ok := s.in.(*os.File); ok {
		fd = int(f.Fd())
		if !term.IsTerminal(fd) {
			return "", ErrNotTerminal
		}
		oldState, err = s.makeRaw(fd)
		if err != nil {
			return "", err
		}
		defer s.restoreRaw(fd, oldState)
	}

	// Hide cursor
	fmt.Fprint(s.out, ansi.HideCursor)
	defer fmt.Fprint(s.out, ansi.ShowCursor)

	for {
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
			fmt.Fprint(s.out, ansi.ClearLine)
			fmt.Fprintf(s.out, "%s%s\r\n", prefix, s.theme.Colorize(opt, color))
			totalLines++

			// Add empty line between options, but not after the last one
			if i < len(s.options)-1 {
				fmt.Fprint(s.out, ansi.ClearLine+"\r\n") // Clear and newline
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
				return "", ErrCancelled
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
		fmt.Fprint(s.out, ansi.CursorUp(totalLines))
	}

	return s.options[s.selected], nil
}
