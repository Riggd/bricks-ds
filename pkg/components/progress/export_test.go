package progress

import "io"

// SetOutput sets the output writer for testing.
func (b *Bar) SetOutput(w io.Writer) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.out = w
	b.colors = nil
}
