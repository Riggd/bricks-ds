package spinner_test

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestSpinner_StartStop(t *testing.T) {
	theme := tokens.DefaultTheme()

	tests := []struct {
		name    string
		variant spinner.SpinnerVariant
	}{
		{"Dots", spinner.VariantDots},
		{"Line", spinner.VariantLine},
		{"MiniDots", spinner.VariantMiniDots},
		{"Pulse", spinner.VariantPulse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := spinner.New(theme, tt.variant)

			// Ensure spinner is not active initially
			if s.IsActive() {
				t.Error("Spinner should not be active initially")
			}

			// Start the spinner
			s.Start("Testing...")

			// Verify state
			if !s.IsActive() {
				t.Error("Spinner should be active after Start()")
			}

			// Wait a bit to let it run a few cycles
			time.Sleep(50 * time.Millisecond)

			// Stop the spinner
			s.Stop()

			// Verify state
			if s.IsActive() {
				t.Error("Spinner should not be active after Stop()")
			}
		})
	}
}

func TestSpinner_NoPanicOnDoubleStartStop(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := spinner.New(theme, spinner.VariantDots)

	s.Start("First")
	s.Start("Second") // Should be ignored

	if s.GetMessage() != "First" {
		t.Errorf("Expected message 'First', got '%s'", s.GetMessage())
	}

	s.Stop()
	s.Stop() // Should be ignored
}

func TestSpinner_Restart(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := spinner.New(theme, spinner.VariantDots)

	s.Start("First run")
	time.Sleep(50 * time.Millisecond)
	s.Stop()

	// Should be able to start again without panic
	s.Start("Second run")
	time.Sleep(50 * time.Millisecond)
	s.Stop()
}

// Run with -race to check the locking.
func TestSpinner_ConcurrentStartStop(t *testing.T) {
	s := spinner.New(tokens.MonochromeTheme(), spinner.VariantDots)
	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.Start("Working")
			s.Stop()
		}()
	}
	wg.Wait()
	if s.IsActive() {
		t.Error("Spinner should not be active after all Stop() calls")
	}
}

func TestNew_Variants(t *testing.T) {
	theme := tokens.DefaultTheme()

	tests := []struct {
		name           string
		variant        spinner.SpinnerVariant
		expectedFrames int
	}{
		{"Dots", spinner.VariantDots, 10},
		{"Line", spinner.VariantLine, 4},
		{"MiniDots", spinner.VariantMiniDots, 10},
		{"Pulse", spinner.VariantPulse, 4},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := spinner.New(theme, tt.variant)
			if len(s.GetFrames()) != tt.expectedFrames {
				t.Errorf("New(%s) has %d frames, expected %d", tt.variant, len(s.GetFrames()), tt.expectedFrames)
			}
		})
	}
}

// ExampleNew demonstrates how to create a new Spinner.
func ExampleNew() {
	theme := tokens.DefaultTheme()
	s := spinner.New(theme, spinner.VariantDots)

	// Start and stop to demonstrate usage
	s.Start("Loading...")
	time.Sleep(10 * time.Millisecond) // Simulate work
	s.Stop()

	fmt.Println("Done")
	// Output: Done
}
