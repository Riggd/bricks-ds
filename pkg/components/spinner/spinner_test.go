package spinner_test

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	bubblespinner "charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestSpinner_StartStop(t *testing.T) {
	theme := tokens.DefaultTheme()

	tests := []struct {
		name    string
		variant spinner.Variant
	}{
		{"Dots", spinner.VariantDots},
		{"Line", spinner.VariantLine},
		{"MiniDots", spinner.VariantMiniDots},
		{"Pulse", spinner.VariantPulse},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			s := spinner.New(theme, tt.variant)
			s.SetOutput(&out)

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
	var out bytes.Buffer
	theme := tokens.DefaultTheme()
	s := spinner.New(theme, spinner.VariantDots)
	s.SetOutput(&out)

	s.Start("First")
	s.Start("Second") // Should be ignored

	if s.GetMessage() != "First" {
		t.Errorf("Expected message 'First', got '%s'", s.GetMessage())
	}

	s.Stop()
	s.Stop() // Should be ignored
}

func TestSpinner_Restart(t *testing.T) {
	var out bytes.Buffer
	theme := tokens.DefaultTheme()
	s := spinner.New(theme, spinner.VariantDots)
	s.SetOutput(&out)

	s.Start("First run")
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	if s.IsActive() {
		t.Fatal("Spinner should not be active after first Stop()")
	}

	// Should be able to start again without panic
	s.Start("Second run")
	if !s.IsActive() {
		t.Fatal("Spinner should be active after restart")
	}
	if s.GetMessage() != "Second run" {
		t.Fatalf("Expected message 'Second run', got %q", s.GetMessage())
	}
	time.Sleep(50 * time.Millisecond)
	s.Stop()
	if s.IsActive() {
		t.Fatal("Spinner should not be active after second Stop()")
	}
}

// Run with -race to check the locking.
func TestSpinner_ConcurrentStartStop(t *testing.T) {
	var out syncWriter
	s := spinner.New(tokens.MonochromeTheme(), spinner.VariantDots)
	s.SetOutput(&out)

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
		variant        spinner.Variant
		expectedFrames int
		firstFrame     string
	}{
		{"Dots", spinner.VariantDots, 10, "⠋"},
		{"Line", spinner.VariantLine, 4, "-"},
		{"MiniDots", spinner.VariantMiniDots, 10, "⠋"},
		{"Pulse", spinner.VariantPulse, 4, "█"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := spinner.New(theme, tt.variant)
			frames := s.GetFrames()
			if len(frames) != tt.expectedFrames {
				t.Errorf("New(%s) has %d frames, expected %d", tt.variant, len(frames), tt.expectedFrames)
			}
			if frames[0] != tt.firstFrame {
				t.Errorf("New(%s) first frame = %q, want %q", tt.variant, frames[0], tt.firstFrame)
			}
		})
	}
}

func TestModel_InitUpdateView(t *testing.T) {
	m := spinner.NewModel(tokens.MonochromeTheme(), spinner.VariantDots, "Loading...")

	if m.Message() != "Loading..." {
		t.Fatalf("Message() = %q, want %q", m.Message(), "Loading...")
	}
	frames := m.Frames()
	if len(frames) != 10 || frames[0] != "⠋" || frames[1] != "⠙" {
		t.Fatalf("unexpected frames: %v", frames)
	}

	if got := m.View().Content; got != "⠋ Loading..." {
		t.Fatalf("initial View().Content = %q, want %q", got, "⠋ Loading...")
	}

	initCmd := m.Init()
	if initCmd == nil {
		t.Fatal("Init() returned nil cmd, expected tick command")
	}

	msg := initCmd()
	if _, ok := msg.(bubblespinner.TickMsg); !ok {
		t.Fatalf("Init()() produced %T, want bubbles/v2/spinner.TickMsg", msg)
	}

	updated, nextCmd := m.Update(msg)
	m = updated.(spinner.Model)
	if nextCmd == nil {
		t.Fatal("Update(TickMsg) returned nil cmd, expected next tick command")
	}
	if got := m.View().Content; got != "⠙ Loading..." {
		t.Fatalf("View().Content after tick = %q, want %q", got, "⠙ Loading...")
	}

	m.SetMessage("Still working")
	if m.Message() != "Still working" {
		t.Fatalf("Message() after SetMessage = %q, want %q", m.Message(), "Still working")
	}
	if got := m.View().Content; got != "⠙ Still working" {
		t.Fatalf("View().Content after SetMessage = %q, want %q", got, "⠙ Still working")
	}

	updated, quitCmd := m.Update(tea.QuitMsg{})
	m = updated.(spinner.Model)
	if quitCmd != nil {
		t.Fatalf("expected nil cmd after QuitMsg, got %v", quitCmd)
	}
	if got := m.View().Content; got != "" {
		t.Fatalf("View().Content after QuitMsg = %q, want empty string", got)
	}
}

func TestModel_MonochromeNoANSI(t *testing.T) {
	variants := []struct {
		variant spinner.Variant
		want    string
	}{
		{spinner.VariantDots, "⠋ Loading..."},
		{spinner.VariantLine, "- Loading..."},
		{spinner.VariantMiniDots, "⠋ Loading..."},
		{spinner.VariantPulse, "█ Loading..."},
	}

	for _, tc := range variants {
		t.Run(string(tc.variant), func(t *testing.T) {
			m := spinner.NewModel(tokens.MonochromeTheme(), tc.variant, "Loading...")
			view := m.View()
			if strings.Contains(view.Content, "\x1b") {
				t.Fatalf("unexpected ANSI escape in monochrome view: %q", view.Content)
			}
			if view.Content != tc.want {
				t.Fatalf("View().Content = %q, want %q", view.Content, tc.want)
			}
		})
	}
}

func TestModel_ColorTheme(t *testing.T) {
	m := spinner.NewModel(tokens.DefaultTheme(), spinner.VariantDots, "Syncing")
	view := m.View()
	if !strings.Contains(view.Content, "Syncing") {
		t.Fatalf("expected view to contain message, got %q", view.Content)
	}
	if !strings.Contains(view.Content, "⠋") {
		t.Fatalf("expected view to contain initial frame, got %q", view.Content)
	}
}

func TestModel_ProgramLifecycle(t *testing.T) {
	var out syncWriter
	m := spinner.NewModel(tokens.MonochromeTheme(), spinner.VariantLine, "Working")

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	p := tea.NewProgram(
		m,
		tea.WithContext(ctx),
		tea.WithInput(nil),
		tea.WithOutput(&out),
		tea.WithWindowSize(80, 24),
		tea.WithColorProfile(colorprofile.ASCII),
		tea.WithoutSignals(),
	)

	done := make(chan error, 1)
	go func() {
		_, err := p.Run()
		done <- err
	}()

	time.Sleep(150 * time.Millisecond)
	p.Quit()

	if err := <-done; err != nil {
		t.Fatalf("Program.Run() failed: %v", err)
	}

	if rendered := out.String(); !strings.Contains(rendered, "Working") {
		t.Fatalf("expected program output to render %q, got %q", "Working", rendered)
	}
}

func TestSpinner_SetOutput(t *testing.T) {
	// Capture os.Stdout to verify spinner never writes UI output to stdout.
	origStdout := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatalf("os.Pipe() failed: %v", err)
	}
	os.Stdout = w
	defer func() {
		os.Stdout = origStdout
	}()

	var out syncWriter
	s := spinner.New(tokens.MonochromeTheme(), spinner.VariantLine)
	s.SetOutput(&out)

	s.Start("Building...")
	if got := s.Message(); got != "Building..." {
		t.Fatalf("Message() = %q, want %q", got, "Building...")
	}
	time.Sleep(150 * time.Millisecond)
	s.Stop()

	_ = w.Close()
	var stdoutBuf bytes.Buffer
	_, _ = stdoutBuf.ReadFrom(r)
	_ = r.Close()

	if stdoutBuf.Len() != 0 {
		t.Fatalf("expected zero stdout output, got %q", stdoutBuf.String())
	}

	rendered := out.String()
	if rendered == "" {
		t.Fatal("expected output written to configured SetOutput writer, got empty string")
	}
	if !strings.Contains(rendered, "Building...") {
		t.Fatalf("expected rendered output to contain message %q, got %q", "Building...", rendered)
	}
}

func TestSpinner_PipedOutputHasNoColor(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("TTY_FORCE", "")
	var out syncWriter
	s := spinner.New(tokens.DefaultTheme(), spinner.VariantLine)
	s.SetOutput(&out)
	s.Start("Building...")
	s.Stop()
	if got, want := out.String(), "- Building...\n"; got != want {
		t.Fatalf("output = %q, want %q", got, want)
	}
}

type syncWriter struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (w *syncWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.Write(p)
}

func (w *syncWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.buf.String()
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

func TestSpinner_SetMessagePiped(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("TTY_FORCE", "")
	var out syncWriter
	s := spinner.New(tokens.DefaultTheme(), spinner.VariantLine)
	s.SetOutput(&out)

	s.SetMessage("ignored") // inactive
	s.Start("one")
	s.SetMessage("two")
	s.SetMessage("two") // unchanged
	if got := s.Message(); got != "two" {
		t.Errorf("Message() = %q, want %q", got, "two")
	}
	s.Stop()
	s.SetMessage("ignored") // inactive

	if got, want := out.String(), "- one\n- two\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}

func TestSpinner_SetMessageConcurrent(t *testing.T) {
	var out syncWriter
	s := spinner.New(tokens.MonochromeTheme(), spinner.VariantDots)
	s.SetOutput(&out)
	s.ForceTerminal()
	s.Start("start")

	var wg sync.WaitGroup
	for i := range 8 {
		wg.Go(func() { s.SetMessage(fmt.Sprint("message ", i)) })
	}
	wg.Go(s.Stop)
	wg.Wait()
	s.Stop()
	if s.IsActive() {
		t.Error("spinner is still active")
	}
}
