package text_input

import (
	"io"

	tea "charm.land/bubbletea/v2"
)

// SetInput sets the input reader for testing.
func (t *TextInput) SetInput(r io.Reader) {
	t.in = r
}

// SetOutput sets the output writer for testing.
func (t *TextInput) SetOutput(w io.Writer) {
	t.out = w
}

// SetProgramOptions sets additional tea.ProgramOption values for testing.
func (t *TextInput) SetProgramOptions(opts ...tea.ProgramOption) {
	t.programOpts = opts
}
