package confirm

import (
	"io"

	tea "charm.land/bubbletea/v2"
)

// SetInput sets the input reader for testing.
func (c *Confirm) SetInput(r io.Reader) {
	c.in = r
}

// SetOutput sets the output writer for testing.
func (c *Confirm) SetOutput(w io.Writer) {
	c.out = w
}

// SetProgramOptions sets additional tea.ProgramOption values for testing.
func (c *Confirm) SetProgramOptions(opts ...tea.ProgramOption) {
	c.opts = opts
}

// GetPrompt returns the prompt for testing.
func (c *Confirm) GetPrompt() string {
	return c.prompt
}

// GetAffirmative returns the affirmative label for testing.
func (c *Confirm) GetAffirmative() string {
	return c.affirmative
}

// GetNegative returns the negative label for testing.
func (c *Confirm) GetNegative() string {
	return c.negative
}

// GetDefault returns the configured default boolean value for testing.
func (c *Confirm) GetDefault() bool {
	return c.defaultVal
}
