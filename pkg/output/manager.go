package output

import (
	"fmt"
	"os"
)

// Manager handles output to stdout and stderr
type Manager struct {
	// Add config fields if needed in future
}

// NewManager creates a new output manager
func NewManager() *Manager {
	return &Manager{}
}

// PrintUI writes user interface messages to Stderr
// This separates UI logs/info from actual data output
func (m *Manager) PrintUI(msg string) {
	fmt.Fprintln(os.Stderr, msg)
}

// PrintData writes raw data/output to Stdout
// This allows piping output cleanly to other tools
func (m *Manager) PrintData(data []byte) {
	fmt.Fprint(os.Stdout, string(data))
}
