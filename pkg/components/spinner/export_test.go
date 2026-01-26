package spinner

// IsActive returns whether the spinner is active.
func (s *Spinner) IsActive() bool {
	return s.active
}

// GetMessage returns the current message.
func (s *Spinner) GetMessage() string {
	return s.message
}

// GetFrames returns the frames for testing.
func (s *Spinner) GetFrames() []string {
	return s.frames
}
