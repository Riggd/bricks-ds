package output

import (
	"fmt"
	"os"
	"sync"

	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/internal/termcolor"
)

// Manager handles output to stdout and stderr
type Manager struct {
	mu     sync.Mutex // guards stderr and ui
	stderr *os.File   // file that ui writes to
	ui     *colorprofile.Writer
}

// NewManager creates a new output manager
func NewManager() *Manager {
	return &Manager{}
}

// PrintUI writes user interface messages to Stderr
// This separates UI logs/info from actual data output
//
// Colors in msg are downgraded to what the terminal supports, and removed if
// Stderr is not a terminal. Set CLICOLOR_FORCE=1 to keep them.
func (m *Manager) PrintUI(msg string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.ui == nil || m.stderr != os.Stderr {
		m.stderr = os.Stderr
		m.ui = termcolor.NewWriter(m.stderr)
	}
	_, _ = fmt.Fprintln(m.ui, msg)
}

// PrintData writes raw data/output to Stdout
// This allows piping output cleanly to other tools. The data is not modified.
func (m *Manager) PrintData(data []byte) {
	fmt.Fprint(os.Stdout, string(data))
}
