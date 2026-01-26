package spinner

import (
	"testing"
	"time"

	"bricks-ds/pkg/tokens"
)

func TestSpinner_StartStop(t *testing.T) {
	theme := tokens.DefaultTheme()

	tests := []struct {
		name    string
		variant SpinnerVariant
	}{
		{"Dots", VariantDots},
		{"Line", VariantLine},
		{"MiniDots", VariantMiniDots},
		{"Pulse", VariantPulse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(theme, tt.variant)

			// Ensure spinner is not active initially
			if s.active {
				t.Error("Spinner should not be active initially")
			}

			// Start the spinner
			s.Start("Testing...")

			// Verify state
			if !s.active {
				t.Error("Spinner should be active after Start()")
			}

			// Wait a bit to let it run a few cycles
			time.Sleep(50 * time.Millisecond)

			// Stop the spinner
			s.Stop()

			// Verify state
			if s.active {
				t.Error("Spinner should not be active after Stop()")
			}
		})
	}
}

func TestSpinner_NoPanicOnDoubleStartStop(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := New(theme, VariantDots)

	s.Start("First")
	s.Start("Second") // Should be ignored

	if s.message != "First" {
		t.Errorf("Expected message 'First', got '%s'", s.message)
	}

	s.Stop()
	s.Stop() // Should be ignored
}

func TestSpinner_Restart(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := New(theme, VariantDots)

	s.Start("First run")
	time.Sleep(50 * time.Millisecond)
	s.Stop()

	// Should be able to start again without panic
	s.Start("Second run")
	time.Sleep(50 * time.Millisecond)
	s.Stop()
}

func TestNew_Variants(t *testing.T) {
	theme := tokens.DefaultTheme()

	tests := []struct {
		name          string
		variant       SpinnerVariant
		expectedFrames int
	}{
		{"Dots", VariantDots, 10},
		{"Line", VariantLine, 4},
		{"MiniDots", VariantMiniDots, 10},
		{"Pulse", VariantPulse, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := New(theme, tt.variant)
			if len(s.frames) != tt.expectedFrames {
				t.Errorf("New(%s) has %d frames, expected %d", tt.variant, len(s.frames), tt.expectedFrames)
			}
		})
	}
}
