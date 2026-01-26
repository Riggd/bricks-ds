package input_select

import (
	"io"

	"golang.org/x/term"
)

// SetInput sets the input reader for testing.
func (s *Selector) SetInput(r io.Reader) {
	s.in = r
}

// SetOutput sets the output writer for testing.
func (s *Selector) SetOutput(w io.Writer) {
	s.out = w
}

// SetTermStateFuncs sets the terminal state functions for testing.
func (s *Selector) SetTermStateFuncs(makeRaw func(int) (*term.State, error), restoreRaw func(int, *term.State) error) {
	s.makeRaw = makeRaw
	s.restoreRaw = restoreRaw
}

// GetPrompt returns the prompt for testing.
func (s *Selector) GetPrompt() string {
	return s.prompt
}

// GetOptions returns the options for testing.
func (s *Selector) GetOptions() []string {
	return s.options
}
