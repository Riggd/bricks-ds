package progress_test

import (
	"bytes"
	"context"
	"fmt"
	"math"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	bubblesprogress "charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/internal/testutil"
	"github.com/riggd/bricks-ds/pkg/components/progress"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestNewModel_DefaultsAndOptions(t *testing.T) {
	m := progress.NewModel(tokens.MonochromeTheme())
	if m.Init() != nil {
		t.Fatal("Init() expected nil cmd")
	}
	if m.Width() != 40 {
		t.Fatalf("default Width() = %d, want 40", m.Width())
	}
	if m.Percent() != 0 {
		t.Fatalf("initial Percent() = %v, want 0", m.Percent())
	}
	if m.Label() != "" {
		t.Fatalf("initial Label() = %q, want empty", m.Label())
	}
	if m.IsAnimating() {
		t.Fatal("initial IsAnimating() = true, want false")
	}

	custom := progress.NewModel(
		tokens.MonochromeTheme(),
		progress.WithWidth(24),
		progress.WithLabel("Uploading"),
		progress.WithoutPercentage(),
		progress.WithSolidFill(),
		progress.WithFillCharacters('#', '-'),
	)
	if custom.Width() != 24 {
		t.Fatalf("custom Width() = %d, want 24", custom.Width())
	}
	if custom.Label() != "Uploading" {
		t.Fatalf("custom Label() = %q, want %q", custom.Label(), "Uploading")
	}

	rendered := custom.ViewAs(0.5)
	want := "Uploading ############------------"
	if rendered != want {
		t.Fatalf("ViewAs(0.5) = %q, want %q", rendered, want)
	}

	// Non-positive width should be ignored.
	ignoredWidth := progress.NewModel(tokens.MonochromeTheme(), progress.WithWidth(0), progress.WithWidth(-10))
	if ignoredWidth.Width() != 40 {
		t.Fatalf("Width() after non-positive options = %d, want 40", ignoredWidth.Width())
	}

	custom.SetLabel("Syncing")
	if custom.Label() != "Syncing" {
		t.Fatalf("Label() after SetLabel = %q, want %q", custom.Label(), "Syncing")
	}
	custom.SetWidth(10)
	if custom.Width() != 10 {
		t.Fatalf("Width() after SetWidth(10) = %d, want 10", custom.Width())
	}
	custom.SetWidth(-5)
	if custom.Width() != 10 {
		t.Fatalf("Width() after SetWidth(-5) = %d, want 10", custom.Width())
	}
}

func TestModel_SetIncrDecrAndClamping(t *testing.T) {
	m := progress.NewModel(tokens.MonochromeTheme())

	tests := []struct {
		name string
		fn   func(*progress.Model) tea.Cmd
		want float64
	}{
		{"SetPercent normal", func(m *progress.Model) tea.Cmd { return m.SetPercent(0.45) }, 0.45},
		{"IncrPercent normal", func(m *progress.Model) tea.Cmd { return m.IncrPercent(0.25) }, 0.70},
		{"IncrPercent clamp max", func(m *progress.Model) tea.Cmd { return m.IncrPercent(0.80) }, 1.0},
		{"DecrPercent normal", func(m *progress.Model) tea.Cmd { return m.DecrPercent(0.35) }, 0.65},
		{"DecrPercent clamp min", func(m *progress.Model) tea.Cmd { return m.DecrPercent(2.0) }, 0.0},
		{"SetPercent negative", func(m *progress.Model) tea.Cmd { return m.SetPercent(-0.5) }, 0.0},
		{"SetPercent above 1", func(m *progress.Model) tea.Cmd { return m.SetPercent(1.75) }, 1.0},
		{"SetPercent NaN", func(m *progress.Model) tea.Cmd { return m.SetPercent(math.NaN()) }, 0.0},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cmd := tc.fn(&m)
			if cmd == nil {
				t.Fatal("expected non-nil frame command")
			}
			if math.Abs(m.Percent()-tc.want) > 1e-9 {
				t.Fatalf("Percent() = %v, want %v", m.Percent(), tc.want)
			}
		})
	}
}

func TestModel_UpdateFrameMsgAnimation(t *testing.T) {
	m := progress.NewModel(
		tokens.MonochromeTheme(),
		progress.WithWidth(20),
		progress.WithLabel("Build"),
		progress.WithSpringOptions(18.0, 1.0),
	)

	cmd := m.SetPercent(0.75)
	if cmd == nil {
		t.Fatal("SetPercent returned nil cmd")
	}
	if !m.IsAnimating() {
		t.Fatal("expected IsAnimating() = true after SetPercent(0.75)")
	}

	msg := cmd()
	if _, ok := msg.(bubblesprogress.FrameMsg); !ok {
		t.Fatalf("SetPercent()() produced %T, want bubbles/v2/progress.FrameMsg", msg)
	}

	updated, nextCmd := m.Update(msg)
	m = updated.(progress.Model)
	if nextCmd == nil {
		t.Fatal("expected next frame command while animating")
	}

	// Step remaining frames synchronously by driving returned commands until equilibrium.
	for i := 0; i < 200 && m.IsAnimating(); i++ {
		if nextCmd == nil {
			t.Fatalf("animation stopped early at step %d", i)
		}
		frame := nextCmd()
		updated, nextCmd = m.Update(frame)
		m = updated.(progress.Model)
	}

	if m.IsAnimating() {
		t.Fatal("progress model did not reach equilibrium within 200 frames")
	}

	// Once at equilibrium, a subsequent FrameMsg stops chaining.
	if nextCmd != nil {
		frame := nextCmd()
		updated, finalCmd := m.Update(frame)
		m = updated.(progress.Model)
		if finalCmd != nil {
			t.Fatalf("expected nil cmd after reaching equilibrium, got %v", finalCmd)
		}
	}

	view := m.View().Content
	testutil.AssertNoANSI(t, view)
	if !strings.Contains(view, "Build") {
		t.Fatalf("expected view %q to contain label %q", view, "Build")
	}
	if !strings.Contains(view, "75%") {
		t.Fatalf("expected view %q to contain %q", view, "75%")
	}
}

func TestModel_MonochromeNoANSI(t *testing.T) {
	cases := []struct {
		name string
		opts []progress.Option
	}{
		{"Default", nil},
		{"WithLabelAndWidth", []progress.Option{progress.WithWidth(25), progress.WithLabel("Testing")}},
		{"WithoutPercentage", []progress.Option{progress.WithWidth(20), progress.WithoutPercentage()}},
		{"WithSolidFill", []progress.Option{progress.WithWidth(20), progress.WithSolidFill()}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m := progress.NewModel(tokens.MonochromeTheme(), tc.opts...)
			testutil.AssertNoANSI(t, m.View().Content)

			for _, pct := range []float64{0, 0.25, 0.5, 1.0} {
				rendered := m.ViewAs(pct)
				testutil.AssertNoANSI(t, rendered)
				if rendered == "" {
					t.Fatalf("ViewAs(%v) returned empty string", pct)
				}
			}

			// Verify View() after advancing one frame also has zero ANSI.
			if cmd := m.SetPercent(0.5); cmd != nil {
				updated, _ := m.Update(cmd())
				m = updated.(progress.Model)
				testutil.AssertNoANSI(t, m.View().Content)
			}
		})
	}
}

func TestModel_ColorThemes(t *testing.T) {
	themes := []struct {
		name  string
		theme tokens.Theme
	}{
		{"Dark", tokens.DefaultTheme()},
		{"Light", tokens.ThemeForMode(tokens.ModeLight)},
	}

	for _, tt := range themes {
		for _, solid := range []bool{false, true} {
			modeName := "Gradient"
			if solid {
				modeName = "Solid"
			}
			t.Run(tt.name+"/"+modeName, func(t *testing.T) {
				opts := []progress.Option{
					progress.WithWidth(30),
					progress.WithLabel("Deploy"),
				}
				if solid {
					opts = append(opts, progress.WithSolidFill())
				}
				m := progress.NewModel(tt.theme, opts...)

				out := m.ViewAs(0.5)
				if !strings.Contains(out, "Deploy") {
					t.Fatalf("expected label in output %q", out)
				}
				if !strings.Contains(out, "50%") {
					t.Fatalf("expected 50%% in output %q", out)
				}
				if !strings.Contains(out, "\x1b[") {
					t.Fatalf("expected ANSI color codes in %s/%s output %q", tt.name, modeName, out)
				}
			})
		}
	}
}

func TestModel_ProgramLifecycle(t *testing.T) {
	m := progress.NewModel(tokens.MonochromeTheme(), progress.WithWidth(20), progress.WithLabel("Run"))
	m.SetPercent(1.0)

	h := testutil.NewProgramHarness(testutil.WithColorProfile(colorprofile.ASCII))
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	p, progCancel := h.NewProgram(ctx, m)
	defer progCancel()

	done := make(chan error, 1)
	go func() {
		_, err := p.Run()
		done <- err
	}()

	time.Sleep(80 * time.Millisecond)
	p.Quit()

	if err := <-done; err != nil {
		t.Fatalf("Program.Run() failed: %v", err)
	}
	if out := h.Output(); !strings.Contains(out, "Run") {
		t.Fatalf("expected program output to contain %q, got %q", "Run", out)
	}
}

func TestBar_SetRenderDoneAndStderrOnly(t *testing.T) {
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
	bar := progress.New(
		tokens.MonochromeTheme(),
		progress.WithWidth(20),
		progress.WithLabel("Fetch"),
	)
	bar.SetOutput(&out)

	if bar.Width() != 20 {
		t.Fatalf("Bar.Width() = %d, want 20", bar.Width())
	}
	if bar.Label() != "Fetch" {
		t.Fatalf("Bar.Label() = %q, want %q", bar.Label(), "Fetch")
	}

	// Done before Set should be a no-op.
	bar.Done()
	if out.String() != "" {
		t.Fatalf("expected no output when Done() called before Set(), got %q", out.String())
	}

	rendered := bar.Render(0.5)
	testutil.AssertNoANSI(t, rendered)
	if !strings.Contains(rendered, "Fetch") || !strings.Contains(rendered, "50%") {
		t.Fatalf("Render(0.5) = %q, expected Fetch and 50%%", rendered)
	}

	bar.Set(0.25)
	bar.Set(1.5) // clamped to 1.0
	if bar.Percent() != 1.0 {
		t.Fatalf("Bar.Percent() = %v, want 1.0", bar.Percent())
	}
	bar.Done()
	bar.Done() // idempotent

	bar.SetLabel("Verify")
	if bar.Label() != "Verify" {
		t.Fatalf("Bar.Label() after SetLabel = %q, want %q", bar.Label(), "Verify")
	}
	bar.Set(0.5)
	bar.Done()

	_ = w.Close()
	var stdoutBuf bytes.Buffer
	_, _ = stdoutBuf.ReadFrom(r)
	_ = r.Close()

	if stdoutBuf.Len() != 0 {
		t.Fatalf("expected zero stdout output, got %q", stdoutBuf.String())
	}

	captured := out.String()
	testutil.AssertNoANSI(t, captured)
	if !strings.Contains(captured, "25%") {
		t.Fatalf("expected 25%% in captured output, got %q", captured)
	}
	if !strings.Contains(captured, "100%") {
		t.Fatalf("expected 100%% in captured output, got %q", captured)
	}
	if !strings.Contains(captured, "Verify") {
		t.Fatalf("expected Verify in captured output, got %q", captured)
	}
}

func TestBar_PipedOutputHasNoColor(t *testing.T) {
	t.Setenv("CLICOLOR_FORCE", "")
	t.Setenv("TTY_FORCE", "")
	var out syncWriter
	bar := progress.New(tokens.DefaultTheme(), progress.WithWidth(20), progress.WithLabel("Fetch"))
	bar.SetOutput(&out)
	bar.Set(0.5)
	bar.Set(1)
	bar.Done()

	testutil.AssertNoANSI(t, out.String())
	if lines := strings.Split(out.String(), "\n"); len(lines) != 3 || !strings.Contains(lines[1], "100%") {
		t.Fatalf("expected one line per update, got %q", lines)
	}
}

func TestBar_ConcurrentAccess(t *testing.T) {
	var out syncWriter
	bar := progress.New(tokens.MonochromeTheme(), progress.WithWidth(20), progress.WithLabel("Race"))
	bar.SetOutput(&out)

	var wg sync.WaitGroup
	for i := 0; i < 4; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for step := 0; step <= 10; step++ {
				pct := float64(step) / 10.0
				bar.Set(pct)
				_ = bar.Render(pct)
				_ = bar.Percent()
			}
			bar.Done()
		}(i)
	}
	wg.Wait()
	testutil.AssertNoANSI(t, out.String())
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

// ExampleNew demonstrates creating and rendering a progress Bar.
func ExampleNew() {
	bar := progress.New(
		tokens.DefaultTheme(),
		progress.WithWidth(30),
		progress.WithLabel("Downloading"),
	)

	bar.Set(0.5)
	bar.Set(1.0)
	bar.Done()

	fmt.Println("Done")
	// Output: Done
}

func TestModel_ViewWithin(t *testing.T) {
	m := progress.NewModel(tokens.MonochromeTheme(), progress.WithWidth(20), progress.WithLabel("Downloading"))
	full := m.ViewAs(0.5)
	for _, tt := range []struct {
		columns int
		label   string
	}{
		{0, "Downloading "}, // unknown
		{80, "Downloading "},
		{32, "Downloading "}, // exact fit
		{25, "Downloading "}, // shorter bar
		{18, "Downlo… "},     // shorter label as well
		{8, ""},
		{1, ""},
	} {
		got := m.ViewWithin(tt.columns, 0.5)
		if !strings.HasPrefix(got, tt.label) {
			t.Errorf("ViewWithin(%d) = %q, want prefix %q", tt.columns, got, tt.label)
		}
		switch {
		case tt.columns == 0 || tt.columns >= 32:
			if got != full {
				t.Errorf("ViewWithin(%d) = %q, want %q", tt.columns, got, full)
			}
		case lipgloss.Width(got) > tt.columns:
			t.Errorf("ViewWithin(%d) = %q is %d columns wide", tt.columns, got, lipgloss.Width(got))
		case tt.columns >= 8 && !strings.Contains(got, "50%"):
			t.Errorf("ViewWithin(%d) = %q, want it to show 50%%", tt.columns, got)
		}
	}
}
