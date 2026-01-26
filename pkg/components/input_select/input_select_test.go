package input_select_test

import (
	"fmt"
	"testing"

	"bricks-ds/pkg/components/input_select"
	"bricks-ds/pkg/testutil"
	"bricks-ds/pkg/tokens"
)

func TestNew(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := input_select.New(theme, "Prompt", []string{"A", "B"})

	if s == nil {
		t.Fatal("New returned nil")
	}
	if s.GetPrompt() != "Prompt" {
		t.Errorf("Expected prompt 'Prompt', got '%s'", s.GetPrompt())
	}
	if len(s.GetOptions()) != 2 {
		t.Errorf("Expected 2 options, got %d", len(s.GetOptions()))
	}
}

func TestRun_Selection(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Simulate user pressing "Enter" (ASCII 13) immediately
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{13})

	s := input_select.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)
	s.SetTermStateFuncs(testutil.MockMakeRaw, testutil.MockRestoreRaw)

	choice, err := s.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if choice != "Option 1" {
		t.Errorf("Expected 'Option 1', got '%s'", choice)
	}
}

func TestRun_Navigation(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Simulate: Down Arrow (Escape [ B), then Enter (13)
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{27, 91, 66, 13})

	s := input_select.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)
	s.SetTermStateFuncs(testutil.MockMakeRaw, testutil.MockRestoreRaw)

	choice, err := s.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if choice != "Option 2" {
		t.Errorf("Expected 'Option 2', got '%s'", choice)
	}
}

func TestRun_NavigationBounds(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Simulate: Up Arrow (should stay at 0), then Enter
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{27, 91, 65, 13})

	s := input_select.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)
	s.SetTermStateFuncs(testutil.MockMakeRaw, testutil.MockRestoreRaw)

	choice, err := s.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if choice != "Option 1" {
		t.Errorf("Expected 'Option 1' (clamped), got '%s'", choice)
	}
}

func TestRun_Cancellation(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Simulate: Ctrl+C (ASCII 3)
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{3})

	s := input_select.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)
	s.SetTermStateFuncs(testutil.MockMakeRaw, testutil.MockRestoreRaw)

	_, err := s.Run()
	if err == nil {
		t.Fatal("Expected error on cancellation, got nil")
	}
	if err.Error() != "cancelled" {
		t.Errorf("Expected 'cancelled' error, got '%v'", err)
	}
}

func TestRun_ReadError(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Mock reader that returns error
	errReader := &testutil.ErroredReader{Err: fmt.Errorf("read error")}

	s := input_select.New(theme, "Prompt", []string{"A"})
	s.SetInput(errReader)
	s.SetOutput(testutil.NewTUIHarness().Out) // Dummy output
	s.SetTermStateFuncs(testutil.MockMakeRaw, testutil.MockRestoreRaw)

	_, err := s.Run()
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

// ExampleNew demonstrates how to create a new Selector.
func ExampleNew() {
	theme := tokens.DefaultTheme()
	s := input_select.New(theme, "Pick a fruit:", []string{"Apple", "Banana", "Cherry"})

	// Verify defaults (just for example purposes)
	if s.GetPrompt() == "Pick a fruit:" {
		fmt.Println("Selector created successfully")
	}
	// Output: Selector created successfully
}
