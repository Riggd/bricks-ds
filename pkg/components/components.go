// Package components holds the errors shared by all Bricks-DS components, which
// live in its subpackages.
package components

import "errors"

var (
	// ErrCancelled is returned when the user cancels a component (for example,
	// with Ctrl+C or Esc). Command-line programs should exit with status 130.
	ErrCancelled = errors.New("cancelled")
	// ErrNotTerminal is returned by interactive components when input is not a
	// terminal, for example when stdin is piped.
	ErrNotTerminal = errors.New("input is not a terminal")
)
