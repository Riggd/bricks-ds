package spinner

import "io"

// IsActive returns whether the spinner is active.
func (s *Spinner) IsActive() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.active
}

// GetMessage returns the current message.
func (s *Spinner) GetMessage() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.message
}

// GetFrames returns the frames for testing.
func (s *Spinner) GetFrames() []string {
	frames := make([]string, len(s.frames))
	copy(frames, s.frames)
	return frames
}

// SetOutput sets the output writer for testing.
func (s *Spinner) SetOutput(w io.Writer) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.out = w
}

// ForceTerminal treats the output as a terminal for testing.
func (s *Spinner) ForceTerminal() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.forceTerminal = true
}
