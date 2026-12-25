package input_select_test

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/riggd/bricks-ds/pkg/components/input_select"
	"github.com/riggd/bricks-ds/pkg/testutil"
	"github.com/riggd/bricks-ds/pkg/tokens"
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
	if !errors.Is(err, input_select.ErrCancelled) {
		t.Errorf("Expected ErrCancelled, got '%v'", err)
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

func TestRun_NoOptions(t *testing.T) {
	s := input_select.New(tokens.MonochromeTheme(), "Prompt", nil)
	if _, err := s.Run(); !errors.Is(err, input_select.ErrNoOptions) {
		t.Errorf("Expected ErrNoOptions, got '%v'", err)
	}
}

func TestRun_PipedInput(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()

	harness := testutil.NewTUIHarness()
	s := input_select.New(tokens.MonochromeTheme(), "Prompt", []string{"A"})
	s.SetInput(r)
	s.SetOutput(harness.Out)

	if _, err := s.Run(); !errors.Is(err, input_select.ErrNotTerminal) {
		t.Errorf("Expected ErrNotTerminal, got '%v'", err)
	}
	if harness.Output() != "" {
		t.Errorf("Expected no output, got %q", harness.Output())
	}
}

func TestRun_NoGapAfterSelection(t *testing.T) {
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{13})

	s := input_select.New(tokens.MonochromeTheme(), "Prompt", []string{"A", "B"})
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)

	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	// The cursor must rest on the line right below the last option.
	if want := "  B\r\n\x1b[?25h"; !strings.HasSuffix(harness.Output(), want) {
		t.Errorf("Output ends with %q, want suffix %q", harness.Output(), want)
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
