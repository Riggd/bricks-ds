package testutil_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/testutil"
)

type spyTB struct {
	testing.TB
	failed bool
	msg    string
}

func (s *spyTB) Helper() {}

func (s *spyTB) Fatal(args ...any) {
	s.failed = true
}

func (s *spyTB) Fatalf(format string, args ...any) {
	s.failed = true
}

type sampleMsg struct{}

type testModel struct {
	items     []string
	cursor    int
	width     int
	height    int
	confirmed bool
	cancelled bool
	styled    bool
	emitCmd   bool
}

func (m testModel) Init() tea.Cmd {
	return nil
}

func (m testModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.InterruptMsg:
		m.cancelled = true
		return m, tea.Quit
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelled = true
			return m, tea.Quit
		case "down", "j":
			if m.cursor < len(m.items)-1 {
				m.cursor++
			}
			if m.emitCmd {
				return m, func() tea.Msg { return sampleMsg{} }
			}
		case "up", "k":
			if m.cursor > 0 {
				m.cursor--
			}
		case "enter":
			m.confirmed = true
			return m, tea.Quit
		}
	}
	return m, nil
}

func (m testModel) View() tea.View {
	text := "empty"
	if len(m.items) > 0 && m.cursor < len(m.items) {
		text = "selected:" + m.items[m.cursor]
	}
	if m.styled {
		text = lipgloss.NewStyle().Foreground(lipgloss.Color("#00ADD8")).Render(text)
	}
	return tea.NewView(text)
}

func TestKeyHelpers(t *testing.T) {
	tests := []struct {
		name     string
		msg      tea.KeyPressMsg
		wantStr  string
		wantText string
	}{
		{
			name:     "printable rune",
			msg:      testutil.KeyPress('j'),
			wantStr:  "j",
			wantText: "j",
		},
		{
			name:     "enter key",
			msg:      testutil.KeyPress(tea.KeyEnter),
			wantStr:  "enter",
			wantText: "",
		},
		{
			name:     "down arrow",
			msg:      testutil.KeyPress(tea.KeyDown),
			wantStr:  "down",
			wantText: "",
		},
		{
			name:     "space key",
			msg:      testutil.KeyPress(tea.KeySpace),
			wantStr:  "space",
			wantText: "",
		},
		{
			name:     "ctrl+c",
			msg:      testutil.CtrlKey('c'),
			wantStr:  "ctrl+c",
			wantText: "",
		},
		{
			name:     "alt+x",
			msg:      testutil.AltKey('x'),
			wantStr:  "alt+x",
			wantText: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.msg.String(); got != tc.wantStr {
				t.Fatalf("String() = %q, want %q", got, tc.wantStr)
			}
			if got := tc.msg.Key().Text; got != tc.wantText {
				t.Fatalf("Key().Text = %q, want %q", got, tc.wantText)
			}
		})
	}
}

func TestStepModel(t *testing.T) {
	initial := testModel{items: []string{"alpha", "beta", "gamma"}}

	// Zero messages produces nil cmd and preserves model.
	unchanged, cmd := testutil.StepModel(initial)
	if cmd != nil {
		t.Fatalf("expected nil cmd on zero messages, got %v", cmd)
	}
	if unchanged.(testModel).cursor != 0 {
		t.Fatalf("expected cursor 0, got %d", unchanged.(testModel).cursor)
	}

	// Single quit command.
	next, cmd := testutil.StepModel(
		initial,
		testutil.KeyPress(tea.KeyDown),
		testutil.KeyPress(tea.KeyEnter),
	)
	got := next.(testModel)
	if got.cursor != 1 || !got.confirmed || got.cancelled {
		t.Fatalf("unexpected model state: %+v", got)
	}
	testutil.AssertQuitCmd(t, cmd)

	// Multiple commands batched together.
	batchStart := testModel{items: []string{"alpha", "beta"}, emitCmd: true}
	_, batchCmd := testutil.StepModel(
		batchStart,
		testutil.KeyPress('j'),
		testutil.CtrlKey('c'),
	)
	testutil.AssertQuitCmd(t, batchCmd)
}

func TestAssertNoANSI(t *testing.T) {
	testutil.AssertNoANSI(t, "plain output without escapes")

	spy := &spyTB{TB: t}
	testutil.AssertNoANSI(spy, "\x1b[38;2;0;173;216mcolored\x1b[0m")
	if !spy.failed {
		t.Fatal("expected AssertNoANSI to fail when ANSI escape is present")
	}

	spyOSC := &spyTB{TB: t}
	testutil.AssertNoANSI(spyOSC, "\x1b]0;window title\x07")
	if !spyOSC.failed {
		t.Fatal("expected AssertNoANSI to fail when OSC escape is present")
	}
}

func TestAssertMsg(t *testing.T) {
	want := tea.WindowSizeMsg{Width: 1, Height: 2}
	testutil.AssertMsg(t, func() tea.Msg { return want }, want)

	for name, cmd := range map[string]tea.Cmd{
		"nil command":     nil,
		"different type":  tea.Quit,
		"different value": func() tea.Msg { return tea.WindowSizeMsg{Width: 3} },
	} {
		spy := &spyTB{TB: t}
		testutil.AssertMsg(spy, cmd, want)
		if !spy.failed {
			t.Errorf("%s: expected AssertMsg to fail", name)
		}
	}
}

func TestAssertQuitCmdFailures(t *testing.T) {
	spyNil := &spyTB{TB: t}
	testutil.AssertQuitCmd(spyNil, nil)
	if !spyNil.failed {
		t.Fatal("expected AssertQuitCmd to fail on nil cmd")
	}

	spyOther := &spyTB{TB: t}
	testutil.AssertQuitCmd(spyOther, func() tea.Msg { return sampleMsg{} })
	if !spyOther.failed {
		t.Fatal("expected AssertQuitCmd to fail on non-quit cmd")
	}
}

func TestProgramHarnessRunAndDefaults(t *testing.T) {
	m := testModel{items: []string{"one", "two", "three"}, styled: true}
	h := testutil.NewProgramHarness()
	h.WriteInput([]byte("\x1b[B")) // Down arrow
	h.WriteString("\r")            // Enter

	finalModel, err := h.Run(t.Context(), m)
	if err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	got := finalModel.(testModel)
	if !got.confirmed || got.cursor != 1 {
		t.Fatalf("unexpected final model: %+v", got)
	}
	if got.width != testutil.DefaultWidth || got.height != testutil.DefaultHeight {
		t.Fatalf("window size = %dx%d, want %dx%d", got.width, got.height, testutil.DefaultWidth, testutil.DefaultHeight)
	}

	out := h.Output()
	if !strings.Contains(out, "selected:two") {
		t.Fatalf("expected output to contain %q, got %q", "selected:two", out)
	}
	// Default profile is colorprofile.ASCII, so SGR foreground color escapes are stripped.
	if strings.Contains(out, "\x1b[38;") {
		t.Fatalf("expected no SGR color escape under ASCII color profile, got %q", out)
	}
	testutil.AssertNoANSI(t, (testModel{items: []string{"one", "two"}}).View().Content)
}

func TestProgramHarnessOptions(t *testing.T) {
	t.Run("custom window size and truecolor profile", func(t *testing.T) {
		m := testModel{items: []string{"one"}, styled: true}
		finalModel, out, err := testutil.RunModel(
			t.Context(),
			m,
			"\r",
			testutil.WithWindowSize(120, 40),
			testutil.WithColorProfile(colorprofile.TrueColor),
		)
		if err != nil {
			t.Fatalf("RunModel() error = %v", err)
		}
		got := finalModel.(testModel)
		if got.width != 120 || got.height != 40 {
			t.Fatalf("window size = %dx%d, want 120x40", got.width, got.height)
		}
		if !strings.Contains(out, "\x1b[") {
			t.Fatalf("expected ANSI color escape under TrueColor profile, got %q", out)
		}
	})

	t.Run("without renderer and custom input", func(t *testing.T) {
		m := testModel{items: []string{"one", "two"}}
		customIn := strings.NewReader("\r")
		h := testutil.NewProgramHarness(
			testutil.WithInput(customIn),
			testutil.WithoutRenderer(),
			testutil.WithTeaOptions(tea.WithWindowSize(64, 20)),
		)
		finalModel, err := h.Run(t.Context(), m)
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
		got := finalModel.(testModel)
		if !got.confirmed || got.width != 64 || got.height != 20 {
			t.Fatalf("unexpected model state: %+v", got)
		}
		if h.Output() != "" {
			t.Fatalf("expected empty output with WithoutRenderer, got %q", h.Output())
		}
	})

	t.Run("bounded timeout cancels hung model", func(t *testing.T) {
		m := testModel{items: []string{"one"}}
		h := testutil.NewProgramHarness(
			testutil.WithInput(bytes.NewBuffer(nil)),
			testutil.WithTimeout(30*time.Millisecond),
		)
		_, err := h.Run(t.Context(), m)
		if !errors.Is(err, tea.ErrProgramKilled) {
			t.Fatalf("expected tea.ErrProgramKilled on timeout, got %v", err)
		}
	})
}

func TestRunModelCancelAndNewTestProgram(t *testing.T) {
	m := testModel{items: []string{"one", "two"}}
	finalModel, _, err := testutil.RunModel(t.Context(), m, "\x03")
	if err != nil {
		t.Fatalf("RunModel() ctrl+c error = %v", err)
	}
	if !finalModel.(testModel).cancelled {
		t.Fatal("expected model to record cancellation on ctrl+c")
	}

	var in, out bytes.Buffer
	in.WriteString("\r")
	p, cancel := testutil.NewTestProgram(context.Background(), m, &in, &out)
	defer cancel()

	res, err := p.Run()
	if err != nil {
		t.Fatalf("NewTestProgram Run() error = %v", err)
	}
	if !res.(testModel).confirmed {
		t.Fatal("expected model to confirm via NewTestProgram")
	}
	if !strings.Contains(out.String(), "selected:one") {
		t.Fatalf("expected NewTestProgram output to contain %q, got %q", "selected:one", out.String())
	}
}
