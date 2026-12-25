package table

import (
	"io"

	tea "charm.land/bubbletea/v2"
)

// SetInput sets the input reader for testing.
func (t *Table) SetInput(r io.Reader) {
	t.in = r
}

// SetOutput sets the output writer for testing.
func (t *Table) SetOutput(w io.Writer) {
	t.out = w
}

// SetProgramOptions sets additional tea.ProgramOption values for testing.
func (t *Table) SetProgramOptions(opts ...tea.ProgramOption) {
	t.programOpts = opts
}
