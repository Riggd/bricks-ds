package inputselect

import (
	"io"

	tea "charm.land/bubbletea/v2"
)

// SetInput sets the input reader for testing.
func (s *Selector) SetInput(r io.Reader) {
	s.in = r
}

// SetOutput sets the output writer for testing.
func (s *Selector) SetOutput(w io.Writer) {
	s.out = w
}

// SetProgramOptions sets additional tea.ProgramOption values for testing.
func (s *Selector) SetProgramOptions(opts ...tea.ProgramOption) {
	s.programOpts = opts
}

// GetPrompt returns the prompt for testing.
func (s *Selector) GetPrompt() string {
	return s.prompt
}

// GetOptions returns a copy of the options for testing.
func (s *Selector) GetOptions() []string {
	return append([]string(nil), s.options...)
}
