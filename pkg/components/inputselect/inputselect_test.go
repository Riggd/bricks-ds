package inputselect_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/internal/testutil"
	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func newTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func configureTestSelector(t *testing.T, s *inputselect.Selector, harness *testutil.TUIHarness) {
	t.Helper()
	s.SetInput(harness.In)
	s.SetOutput(harness.Out)
	s.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)
}

func TestNew(t *testing.T) {
	theme := tokens.DefaultTheme()
	s := inputselect.New(theme, "Prompt", []string{"A", "B"})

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

func TestModel_Init(t *testing.T) {
	m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", []string{"A", "B"})
	if cmd := m.Init(); cmd != nil {
		t.Fatalf("expected nil Init cmd, got %v", cmd)
	}
	if m.Prompt() != "Pick:" {
		t.Errorf("Prompt() = %q, want %q", m.Prompt(), "Pick:")
	}
	if m.Index() != 0 {
		t.Errorf("Index() = %d, want 0", m.Index())
	}
	if m.Selected() != "A" {
		t.Errorf("Selected() = %q, want %q", m.Selected(), "A")
	}
	if m.Done() {
		t.Error("Done() should be false initially")
	}
	if m.Cancelled() {
		t.Error("Cancelled() should be false initially")
	}

	opts := m.Options()
	opts[0] = "MUTATED"
	if got := m.Options()[0]; got != "A" {
		t.Errorf("Options() did not return defensive copy; got %q", got)
	}
}

func TestModel_NavigationAndBounds(t *testing.T) {
	m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", []string{"A", "B", "C"})

	// Clamp at top
	for _, msg := range []tea.KeyPressMsg{
		{Code: tea.KeyUp},
		{Code: 'k', Text: "k"},
	} {
		updated, cmd := m.Update(msg)
		m = updated.(inputselect.Model)
		if cmd != nil {
			t.Fatalf("unexpected cmd on clamped up: %v", cmd)
		}
		if m.Index() != 0 {
			t.Fatalf("Index() = %d, want 0", m.Index())
		}
	}

	// Move down with arrow and 'j'
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Index() != 1 || m.Selected() != "B" {
		t.Fatalf("after KeyDown: index=%d selected=%q cmd=%v", m.Index(), m.Selected(), cmd)
	}

	updated, cmd = m.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Index() != 2 || m.Selected() != "C" {
		t.Fatalf("after 'j': index=%d selected=%q cmd=%v", m.Index(), m.Selected(), cmd)
	}

	// Clamp at bottom
	for _, msg := range []tea.KeyPressMsg{
		{Code: tea.KeyDown},
		{Code: 'j', Text: "j"},
	} {
		updated, cmd := m.Update(msg)
		m = updated.(inputselect.Model)
		if cmd != nil {
			t.Fatalf("unexpected cmd on clamped down: %v", cmd)
		}
		if m.Index() != 2 {
			t.Fatalf("Index() = %d, want 2", m.Index())
		}
	}

	// Move back up with 'k' and KeyUp
	updated, cmd = m.Update(tea.KeyPressMsg{Code: 'k', Text: "k"})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Index() != 1 {
		t.Fatalf("after 'k': index=%d cmd=%v", m.Index(), cmd)
	}

	updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Index() != 0 {
		t.Fatalf("after KeyUp: index=%d cmd=%v", m.Index(), cmd)
	}
}

func TestModel_Confirm(t *testing.T) {
	m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", []string{"A", "B"})

	updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
	m = updated.(inputselect.Model)

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(inputselect.Model)

	if !m.Done() {
		t.Fatal("Done() = false, want true")
	}
	if m.Cancelled() {
		t.Fatal("Cancelled() = true, want false")
	}
	if m.Selected() != "B" {
		t.Fatalf("Selected() = %q, want %q", m.Selected(), "B")
	}
	testutil.AssertMsg(t, cmd, inputselect.DoneMsg{Index: 1, Value: "B"})

	// Further updates after Done are ignored
	updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyUp})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Index() != 1 {
		t.Fatalf("expected no-op after done, got index=%d cmd=%v", m.Index(), cmd)
	}
}

func TestModel_Cancellation(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
	}{
		{name: "Ctrl+C", msg: tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}},
		{name: "Esc", msg: tea.KeyPressMsg{Code: tea.KeyEsc}},
		{name: "InterruptMsg", msg: tea.InterruptMsg{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", []string{"A", "B"})
			updated, cmd := m.Update(tt.msg)
			m = updated.(inputselect.Model)

			if !m.Cancelled() {
				t.Fatal("Cancelled() = false, want true")
			}
			if m.Done() {
				t.Fatal("Done() = true, want false")
			}
			if m.Selected() != "" {
				t.Fatalf("Selected() = %q, want empty string", m.Selected())
			}
			testutil.AssertMsg(t, cmd, inputselect.CancelledMsg{})

			// Further updates after Cancelled are ignored
			updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
			m = updated.(inputselect.Model)
			if cmd != nil || m.Done() {
				t.Fatalf("expected no-op after cancel, got done=%v cmd=%v", m.Done(), cmd)
			}
		})
	}
}

func TestModel_EmptyOptions(t *testing.T) {
	m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", nil)
	if m.Selected() != "" {
		t.Fatalf("Selected() = %q, want empty string", m.Selected())
	}

	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	m = updated.(inputselect.Model)
	if cmd != nil || m.Done() {
		t.Fatalf("expected Enter on empty options to be no-op, got done=%v cmd=%v", m.Done(), cmd)
	}

	view := m.View()
	if view.Content != "Pick:" {
		t.Fatalf("View().Content = %q, want %q", view.Content, "Pick:")
	}
}

func TestModel_ViewMonochromeAndColor(t *testing.T) {
	mono := inputselect.NewModel(tokens.MonochromeTheme(), "Pick one:", []string{"Alpha", "Beta", "Gamma"})
	v := mono.View()
	if strings.Contains(v.Content, "\x1b[") {
		t.Fatalf("unexpected ANSI escape in monochrome view: %q", v.Content)
	}

	want := "Pick one:\n> Alpha\n  Beta\n  Gamma"
	if v.Content != want {
		t.Fatalf("monochrome view mismatch:\ngot:  %q\nwant: %q", v.Content, want)
	}
	if strings.HasSuffix(v.Content, "\n") {
		t.Fatalf("view should not have trailing newline: %q", v.Content)
	}

	updated, _ := mono.Update(tea.KeyPressMsg{Code: 'j', Text: "j"})
	mono = updated.(inputselect.Model)
	wantMoved := "Pick one:\n  Alpha\n> Beta\n  Gamma"
	if got := mono.View().Content; got != wantMoved {
		t.Fatalf("moved view mismatch:\ngot:  %q\nwant: %q", got, wantMoved)
	}

	// Colored dark and light themes should include ANSI color escapes when rendered
	for _, theme := range []tokens.Theme{
		tokens.ThemeForMode(tokens.ModeDark),
		tokens.ThemeForMode(tokens.ModeLight),
	} {
		colored := inputselect.NewModel(theme, "Pick one:", []string{"Alpha", "Beta"})
		cv := colored.View()
		if !strings.Contains(cv.Content, "\x1b[") {
			t.Fatalf("expected ANSI color codes for %s theme view: %q", theme.Mode, cv.Content)
		}
		if !strings.Contains(cv.Content, "Pick one:") || !strings.Contains(cv.Content, "> ") || !strings.Contains(cv.Content, "Alpha") || !strings.Contains(cv.Content, "  ") || !strings.Contains(cv.Content, "Beta") {
			t.Fatalf("colored view missing expected text: %q", cv.Content)
		}
		if strings.HasSuffix(cv.Content, "\n") {
			t.Fatalf("colored view should not have trailing newline: %q", cv.Content)
		}
		if cv.AltScreen {
			t.Fatal("expected inline view (AltScreen=false)")
		}
		if cv.Cursor != nil {
			t.Fatal("expected hidden cursor (Cursor=nil)")
		}
	}
}

func TestModel_ScrollsToFitHeight(t *testing.T) {
	var options, multiline []string
	for i := range 20 {
		options = append(options, fmt.Sprintf("opt-%02d", i))
		multiline = append(multiline, fmt.Sprintf("opt-%02d\ndetails", i))
	}

	for name, tc := range map[string]struct {
		prompt  string
		options []string
	}{
		"prompt":            {"Pick", options},
		"no prompt":         {"", options},
		"multi-line prompt": {"Pick\none", options},
		"multi-line option": {"Pick", multiline},
	} {
		t.Run(name, func(t *testing.T) {
			var m tea.Model = inputselect.NewModel(tokens.MonochromeTheme(), tc.prompt, tc.options)
			height := 0
			check := func() {
				t.Helper()
				content := m.View().Content
				if lines := strings.Count(content, "\n") + 1; height > 0 && lines > height {
					t.Fatalf("view has %d lines, want at most %d:\n%s", lines, height, content)
				}
				want := fmt.Sprintf("> opt-%02d", m.(inputselect.Model).Index())
				if !strings.Contains(content, want) {
					t.Fatalf("selected option %q is not visible:\n%s", want, content)
				}
			}
			resize := func(h int) {
				t.Helper()
				height = h
				m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: h})
				check()
			}

			resize(8)
			for range options {
				m, _ = m.Update(testutil.KeyPress(tea.KeyDown))
				check()
			}
			// Shrinking keeps the selection visible, growing fills the space again.
			resize(5)
			resize(50)
			if content := m.View().Content; !strings.Contains(content, "opt-00") {
				t.Fatalf("expected all options after growing:\n%s", content)
			}
			resize(6)
			for range options {
				m, _ = m.Update(testutil.KeyPress(tea.KeyUp))
				check()
			}
		})
	}
}

func TestModel_PromptWraps(t *testing.T) {
	prompt := "Which of these environments should we deploy to?"
	options := []string{"dev", "staging", "prod", "dr"}
	var m tea.Model = inputselect.NewModel(tokens.DefaultTheme(), prompt, options)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 20, Height: 5})
	for range options {
		lines := strings.Split(ansi.Strip(m.View().Content), "\n")
		if len(lines) > 5 {
			t.Fatalf("view has %d lines, want at most 5: %q", len(lines), lines)
		}
		for _, line := range lines {
			if ansi.StringWidth(line) > 20 {
				t.Fatalf("line is wider than 20 columns: %q", line)
			}
		}
		text := strings.Join(strings.Fields(strings.Join(lines, " ")), " ")
		if !strings.HasPrefix(text, prompt) {
			t.Fatalf("view does not start with the whole prompt: %q", text)
		}
		if want := "> " + m.(inputselect.Model).Selected(); !strings.Contains(text, want) {
			t.Fatalf("view is missing %q: %q", want, text)
		}
		m, _ = m.Update(testutil.KeyPress(tea.KeyDown))
	}
}

func TestWithSelected(t *testing.T) {
	options := []string{"A", "B", "C"}
	for index, want := range map[int]string{0: "A", 1: "B", 2: "C", 3: "C", -1: "A"} {
		m := inputselect.NewModel(tokens.MonochromeTheme(), "", options, nil, inputselect.WithSelected(index))
		if m.Selected() != want || !strings.Contains(m.View().Content, "> "+want) {
			t.Errorf("WithSelected(%d): Selected() = %q, want %q, view:\n%s", index, m.Selected(), want, m.View().Content)
		}
	}

	empty := inputselect.NewModel(tokens.MonochromeTheme(), "", nil, inputselect.WithSelected(2))
	if empty.Index() != 0 || empty.Selected() != "" {
		t.Errorf("no options: Index() = %d, Selected() = %q", empty.Index(), empty.Selected())
	}

	// The preselected option is scrolled into view.
	var m tea.Model = inputselect.NewModel(tokens.MonochromeTheme(), "", options, inputselect.WithSelected(2))
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 2})
	if got, want := m.View().Content, "  B\n> C"; got != want {
		t.Errorf("View() = %q, want %q", got, want)
	}

	harness := testutil.NewTUIHarness()
	harness.WriteString("\r")
	s := inputselect.New(tokens.MonochromeTheme(), "Pick", options, inputselect.WithSelected(1))
	configureTestSelector(t, s, harness)
	if got, err := s.Run(); err != nil || got != "B" {
		t.Errorf("Run() = %q, %v, want %q", got, err, "B")
	}
}

func TestModel_TinyHeightShowsSelection(t *testing.T) {
	var m tea.Model = inputselect.NewModel(tokens.MonochromeTheme(), "Pick", []string{"A", "B", "C"})
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 1})
	m, _ = m.Update(testutil.KeyPress(tea.KeyDown))
	if got, want := m.View().Content, "Pick\n> B"; got != want {
		t.Fatalf("View() = %q, want %q", got, want)
	}
}

// embedded is a parent program that finishes only when told to by its child.
type embedded struct {
	child inputselect.Model
	got   tea.Msg
}

func (e embedded) Init() tea.Cmd { return e.child.Init() }

func (e embedded) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case inputselect.DoneMsg, inputselect.CancelledMsg:
		e.got = msg
		return e, tea.Quit
	}
	updated, cmd := e.child.Update(msg)
	e.child = updated.(inputselect.Model)
	return e, cmd
}

func (e embedded) View() tea.View { return e.child.View() }

func TestModel_EmbeddedReportsToParent(t *testing.T) {
	for input, want := range map[string]tea.Msg{
		"\r":   inputselect.DoneMsg{Index: 0, Value: "A"},
		"\x03": inputselect.CancelledMsg{},
	} {
		parent := embedded{child: inputselect.NewModel(tokens.MonochromeTheme(), "Pick", []string{"A", "B"})}
		final, _, err := testutil.RunModel(t.Context(), parent, input)
		if err != nil {
			t.Fatalf("input %q: %v", input, err)
		}
		if got := final.(embedded).got; !reflect.DeepEqual(got, want) {
			t.Errorf("input %q: parent received %#v, want %#v", input, got, want)
		}
	}
}

func TestRun_Selection(t *testing.T) {
	theme := tokens.MonochromeTheme()

	// Simulate user pressing "Enter" (CR) immediately
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{'\r'})

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	configureTestSelector(t, s, harness)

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

	// Simulate: Down Arrow (ESC [ B), then Enter
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte("\x1b[B\r"))

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	configureTestSelector(t, s, harness)

	choice, err := s.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}

	if choice != "Option 2" {
		t.Errorf("Expected 'Option 2', got '%s'", choice)
	}
}

func TestRun_VimNavigation(t *testing.T) {
	theme := tokens.MonochromeTheme()

	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte("jjk\r"))

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2", "Option 3"})
	configureTestSelector(t, s, harness)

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
	harness.WriteInput([]byte("\x1b[A\r"))

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	configureTestSelector(t, s, harness)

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

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	configureTestSelector(t, s, harness)

	_, err := s.Run()
	if !errors.Is(err, inputselect.ErrCancelled) {
		t.Errorf("Expected ErrCancelled, got '%v'", err)
	}
}

func TestRun_EscCancellation(t *testing.T) {
	theme := tokens.MonochromeTheme()

	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{27})

	s := inputselect.New(theme, "Prompt", []string{"Option 1", "Option 2"})
	configureTestSelector(t, s, harness)

	_, err := s.Run()
	if !errors.Is(err, inputselect.ErrCancelled) {
		t.Errorf("Expected ErrCancelled, got '%v'", err)
	}
}

func TestRun_ReadError(t *testing.T) {
	theme := tokens.MonochromeTheme()

	errReader := &testutil.ErroredReader{Err: fmt.Errorf("read error")}
	harness := testutil.NewTUIHarness()

	s := inputselect.New(theme, "Prompt", []string{"A"})
	s.SetInput(errReader)
	s.SetOutput(harness.Out)
	s.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)

	_, err := s.Run()
	if err == nil {
		t.Fatal("Expected error, got nil")
	}
}

func TestRun_NoOptions(t *testing.T) {
	s := inputselect.New(tokens.MonochromeTheme(), "Prompt", nil)
	if _, err := s.Run(); !errors.Is(err, inputselect.ErrNoOptions) {
		t.Errorf("Expected ErrNoOptions, got '%v'", err)
	}
}

func TestRun_PipedInput(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	defer func() { _ = w.Close() }()

	harness := testutil.NewTUIHarness()
	s := inputselect.New(tokens.MonochromeTheme(), "Prompt", []string{"A"})
	s.SetInput(r)
	s.SetOutput(harness.Out)

	if _, err := s.Run(); !errors.Is(err, inputselect.ErrNotTerminal) {
		t.Errorf("Expected ErrNotTerminal, got '%v'", err)
	}
	if harness.Output() != "" {
		t.Errorf("Expected no output, got %q", harness.Output())
	}
}

func TestRun_NOColorOverrideAndMonochrome(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	t.Run("MonochromeTheme strips ANSI color", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		s := inputselect.New(tokens.MonochromeTheme(), "Prompt", []string{"A", "B"})
		configureTestSelector(t, s, harness)

		if _, err := s.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected no foreground color ANSI sequences in monochrome output, got %q", harness.Output())
		}
	})

	t.Run("Explicit color theme overrides NO_COLOR", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		s := inputselect.New(tokens.DefaultTheme(), "Prompt", []string{"A", "B"})
		configureTestSelector(t, s, harness)

		if _, err := s.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected TrueColor ANSI foreground sequences when theme.IsColor=true despite NO_COLOR=1, got %q", harness.Output())
		}
	})
}

func TestRun_NoGapAfterSelection(t *testing.T) {
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{'\r'})

	s := inputselect.New(tokens.MonochromeTheme(), "Prompt", []string{"A", "B"})
	configureTestSelector(t, s, harness)

	if _, err := s.Run(); err != nil {
		t.Fatal(err)
	}
	normalized := strings.ReplaceAll(harness.Output(), "\r\n", "\n")
	// On Windows, the renderer moves the cursor instead of writing the indent.
	if !strings.Contains(normalized, "Prompt\n> A\n  B") && !strings.Contains(normalized, "Prompt\n> A\n\x1b[DB") {
		t.Fatalf("expected clean option spacing in output, got %q", harness.Output())
	}
	// After the last option ("B"), Bubble Tea must advance to the next line
	// before EraseScreenBelow so "  B" is preserved and there is no stray gap.
	idx := strings.LastIndex(normalized, "B")
	if idx == -1 {
		t.Fatalf("missing last option in output: %q", harness.Output())
	}
	tail := normalized[idx+1:]
	if strings.Contains(tail, "\n\n") {
		t.Fatalf("unexpected stray blank line after last option in %q", tail)
	}
	if !strings.Contains(tail, "\n\x1b[J") {
		t.Fatalf("expected newline before EraseScreenBelow so last option is not overwritten, got %q", tail)
	}
	if !strings.Contains(tail, "\x1b[?25h") {
		t.Fatalf("expected cursor to be restored on exit, got %q", tail)
	}
}

// ExampleNew demonstrates how to create a new Selector.
func ExampleNew() {
	theme := tokens.DefaultTheme()
	s := inputselect.New(theme, "Pick a fruit:", []string{"Apple", "Banana", "Cherry"})

	// Verify defaults (just for example purposes)
	if s.GetPrompt() == "Pick a fruit:" {
		fmt.Println("Selector created successfully")
	}
	// Output: Selector created successfully
}

func TestSelector_Prompt(t *testing.T) {
	s := inputselect.New(tokens.MonochromeTheme(), "Pick a fruit:", []string{"Apple"})
	if got := s.Prompt(); got != "Pick a fruit:" {
		t.Fatalf("Prompt() = %q, want %q", got, "Pick a fruit:")
	}
}

func TestModel_LongOptionsWrap(t *testing.T) {
	options := []string{"team/service release-1", "team/service release-2", "short"}
	var m tea.Model = inputselect.NewModel(tokens.MonochromeTheme(), "", options)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 16, Height: 4})

	view := func() string {
		lines := strings.Split(m.View().Content, "\n")
		for i := range lines {
			lines[i] = strings.TrimRight(lines[i], " ")
		}
		return strings.Join(lines, "\n")
	}
	if got, want := view(), "> team/service\n  release-1\n  team/service\n  release-2"; got != want {
		t.Errorf("view = %q, want %q", got, want)
	}

	// Showing the last option scrolls the first one away.
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnd})
	if got, want := view(), "  team/service\n  release-2\n> short"; got != want {
		t.Errorf("view after End = %q, want %q", got, want)
	}
}

func TestModel_PageKeys(t *testing.T) {
	var options []string
	for i := range 20 {
		options = append(options, fmt.Sprint("option ", i))
	}
	var m tea.Model = inputselect.NewModel(tokens.MonochromeTheme(), "Pick", options)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 80, Height: 6}) // 5 options per page

	for i, step := range []struct {
		key   rune
		index int
	}{
		{tea.KeyPgDown, 5},
		{tea.KeyPgDown, 10},
		{tea.KeyPgUp, 5},
		{tea.KeyEnd, 19},
		{tea.KeyPgDown, 19},
		{tea.KeyPgUp, 14},
		{tea.KeyHome, 0},
		{tea.KeyPgUp, 0},
	} {
		m, _ = m.Update(tea.KeyPressMsg{Code: step.key})
		if got := m.(inputselect.Model).Index(); got != step.index {
			t.Fatalf("step %d: index = %d, want %d", i, got, step.index)
		}
		view := m.View().Content
		if want := fmt.Sprint("> option ", step.index); !strings.Contains(view+"\n", want+"\n") {
			t.Errorf("step %d: view = %q, want it to contain %q", i, view, want)
		}
		if lines := strings.Count(view, "\n") + 1; lines != 6 {
			t.Errorf("step %d: view has %d lines, want 6", i, lines)
		}
	}
}
