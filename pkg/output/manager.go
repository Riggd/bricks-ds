// Package output separates user interface messages, written to stderr, from
// data, written to stdout.
package output

import (
	"fmt"
	"io"
	"os"
	"sync"

	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/internal/termcolor"
)

// Manager handles output to stdout and stderr. It is safe for concurrent use.
type Manager struct {
	stdout io.Writer // nil means os.Stdout
	stderr io.Writer // nil means os.Stderr

	mu     sync.Mutex // serializes writes and guards ui and uiFile
	ui     *colorprofile.Writer
	uiFile *os.File // value of os.Stderr that ui writes to, if stderr is nil
}

// Option configures a Manager.
type Option func(*Manager)

// WithStdout sets the writer used by PrintData (defaults to os.Stdout).
func WithStdout(w io.Writer) Option {
	return func(m *Manager) {
		m.stdout = w
	}
}

// WithStderr sets the writer used by PrintUI (defaults to os.Stderr).
func WithStderr(w io.Writer) Option {
	return func(m *Manager) {
		m.stderr = w
	}
}

// NewManager creates a new output manager
func NewManager(opts ...Option) *Manager {
	m := &Manager{}
	for _, opt := range opts {
		if opt != nil {
			opt(m)
		}
	}
	return m
}

// PrintUI writes user interface messages to Stderr
// This separates UI logs/info from actual data output
//
// Colors in msg are downgraded to what the terminal supports, and removed if
// Stderr is not a terminal. Set CLICOLOR_FORCE=1 to keep them.
//
// Write errors are ignored, because there is nowhere left to report them.
func (m *Manager) PrintUI(msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	_, _ = fmt.Fprintln(m.uiWriterLocked(), msg)
}

// PrintData writes raw data/output to Stdout
// This allows piping output cleanly to other tools. The data is not modified.
//
// It returns an error if the data could not be written completely, for example
// because the disk is full.
func (m *Manager) PrintData(data []byte) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	w := m.stdout
	if w == nil {
		w = os.Stdout
	}
	_, err := w.Write(data)
	return err
}

// uiWriterLocked returns the color-converting writer for Stderr. The writer is
// cached because detecting the supported colors can be slow.
func (m *Manager) uiWriterLocked() io.Writer {
	if m.stderr != nil {
		if m.ui == nil {
			m.ui = termcolor.NewWriter(m.stderr)
		}
		return m.ui
	}
	if m.ui == nil || m.uiFile != os.Stderr {
		m.uiFile = os.Stderr
		m.ui = termcolor.NewWriter(m.uiFile)
	}
	return m.ui
}
