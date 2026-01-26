package testutil

import (
	"bytes"
	"io"

	"golang.org/x/term"
)

// MockMakeRaw simulates term.MakeRaw for testing.
func MockMakeRaw(fd int) (*term.State, error) {
	return &term.State{}, nil
}

// MockRestoreRaw simulates term.Restore for testing.
func MockRestoreRaw(fd int, state *term.State) error {
	return nil
}

// TUIHarness manages input/output buffers for testing TUI components.
type TUIHarness struct {
	In  *bytes.Buffer
	Out *bytes.Buffer
}

// NewTUIHarness creates a new test harness with initialized buffers.
func NewTUIHarness() *TUIHarness {
	return &TUIHarness{
		In:  new(bytes.Buffer),
		Out: new(bytes.Buffer),
	}
}

// WriteInput writes bytes to the input buffer.
func (h *TUIHarness) WriteInput(b []byte) {
	h.In.Write(b)
}

// WriteString writes a string to the input buffer.
func (h *TUIHarness) WriteString(s string) {
	h.In.WriteString(s)
}

// Output returns the string content of the output buffer.
func (h *TUIHarness) Output() string {
	return h.Out.String()
}

// ErroredReader is an io.Reader that always returns an error.
type ErroredReader struct {
	Err error
}

func (e *ErroredReader) Read(p []byte) (n int, err error) {
	return 0, e.Err
}

// FileReader mocks reading from a file.
type FileReader struct {
	io.Reader
}
