package progress

import "io"

// SetOutput sets the output writer for testing.
func (b *Bar) SetOutput(w io.Writer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.out = w
	b.colors = nil
}

// ViewWithin exports viewWithin for testing purposes.
func (m Model) ViewWithin(columns int, percent float64) string {
	return m.viewWithin(columns, percent)
}
