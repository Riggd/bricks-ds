package confirm_test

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
	"github.com/riggd/bricks-ds/pkg/components/confirm"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func newTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func configureTestConfirm(t *testing.T, c *confirm.Confirm, harness *testutil.TUIHarness) {
	t.Helper()
	c.SetInput(harness.In)
	c.SetOutput(harness.Out)
	c.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)
}

func TestNew(t *testing.T) {
	theme := tokens.DefaultTheme()
	c := confirm.New(theme, "Proceed?")
	if c == nil {
		t.Fatal("New returned nil")
	}
	if c.GetPrompt() != "Proceed?" {
		t.Errorf("GetPrompt() = %q, want %q", c.GetPrompt(), "Proceed?")
	}
	if c.GetAffirmative() != "Yes" {
		t.Errorf("GetAffirmative() = %q, want %q", c.GetAffirmative(), "Yes")
	}
	if c.GetNegative() != "No" {
		t.Errorf("GetNegative() = %q, want %q", c.GetNegative(), "No")
	}
	if c.GetDefault() {
		t.Error("GetDefault() = true, want false")
	}

	custom := confirm.New(
		theme,
		"Deploy?",
		nil,
		confirm.WithDefault(true),
		confirm.WithAffirmative("Ship it"),
		confirm.WithNegative("Abort"),
		confirm.WithAffirmative(""),
		confirm.WithNegative(""),
	)
	if !custom.GetDefault() {
		t.Error("GetDefault() = false, want true")
	}
	if custom.GetAffirmative() != "Ship it" {
		t.Errorf("GetAffirmative() = %q, want %q", custom.GetAffirmative(), "Ship it")
	}
	if custom.GetNegative() != "Abort" {
		t.Errorf("GetNegative() = %q, want %q", custom.GetNegative(), "Abort")
	}
}

func TestModel_Init(t *testing.T) {
	m := confirm.NewModel(tokens.MonochromeTheme(), "Continue?")
	if cmd := m.Init(); cmd != nil {
		t.Fatalf("expected nil Init cmd, got %v", cmd)
	}
	if m.Prompt() != "Continue?" {
		t.Errorf("Prompt() = %q, want %q", m.Prompt(), "Continue?")
	}
	if m.Value() {
		t.Error("Value() should default to false")
	}
	if m.Confirmed() {
		t.Error("Confirmed() should be false initially")
	}
	if m.Done() {
		t.Error("Done() should be false initially")
	}
	if m.Cancelled() {
		t.Error("Cancelled() should be false initially")
	}

	mDefaultTrue := confirm.NewModel(tokens.MonochromeTheme(), "Continue?", confirm.WithDefault(true))
	if !mDefaultTrue.Value() {
		t.Error("Value() should be true with WithDefault(true)")
	}
	if mDefaultTrue.Confirmed() {
		t.Error("Confirmed() should be false before submission even with WithDefault(true)")
	}
}

func TestModel_NavigationAndToggle(t *testing.T) {
	m := confirm.NewModel(tokens.MonochromeTheme(), "Continue?")

	// Left / h selects affirmative (true)
	for _, msg := range []tea.KeyPressMsg{
		{Code: tea.KeyLeft},
		{Code: 'h', Text: "h"},
	} {
		// Reset to false first
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyRight})
		m = updated.(confirm.Model)
		if m.Value() {
			t.Fatal("expected Value() == false after KeyRight")
		}

		updated, cmd := m.Update(msg)
		m = updated.(confirm.Model)
		if cmd != nil {
			t.Fatalf("unexpected cmd on navigation: %v", cmd)
		}
		if !m.Value() {
			t.Fatalf("expected Value() == true after %v", msg.String())
		}
		if m.Done() {
			t.Fatal("navigation should not mark Done()")
		}
	}

	// Right / l selects negative (false)
	for _, msg := range []tea.KeyPressMsg{
		{Code: tea.KeyRight},
		{Code: 'l', Text: "l"},
	} {
		updated, _ := m.Update(tea.KeyPressMsg{Code: tea.KeyLeft})
		m = updated.(confirm.Model)
		if !m.Value() {
			t.Fatal("expected Value() == true after KeyLeft")
		}

		updated, cmd := m.Update(msg)
		m = updated.(confirm.Model)
		if cmd != nil {
			t.Fatalf("unexpected cmd on navigation: %v", cmd)
		}
		if m.Value() {
			t.Fatalf("expected Value() == false after %v", msg.String())
		}
		if m.Done() {
			t.Fatal("navigation should not mark Done()")
		}
	}

	// Tab toggles selection
	updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(confirm.Model)
	if cmd != nil || !m.Value() {
		t.Fatalf("after first tab: value=%v cmd=%v, want true, nil", m.Value(), cmd)
	}

	updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
	m = updated.(confirm.Model)
	if cmd != nil || m.Value() {
		t.Fatalf("after second tab: value=%v cmd=%v, want false, nil", m.Value(), cmd)
	}
}

func TestModel_Shortcuts(t *testing.T) {
	tests := []struct {
		name        string
		defaultVal  bool
		msg         tea.KeyPressMsg
		wantValue   bool
		wantConfirm bool
	}{
		{
			name:        "lowercase y confirms true",
			defaultVal:  false,
			msg:         testutil.KeyPress('y'),
			wantValue:   true,
			wantConfirm: true,
		},
		{
			name:        "uppercase Y confirms true",
			defaultVal:  false,
			msg:         testutil.KeyPress('Y'),
			wantValue:   true,
			wantConfirm: true,
		},
		{
			name:        "lowercase n confirms false",
			defaultVal:  true,
			msg:         testutil.KeyPress('n'),
			wantValue:   false,
			wantConfirm: false,
		},
		{
			name:        "uppercase N confirms false",
			defaultVal:  true,
			msg:         testutil.KeyPress('N'),
			wantValue:   false,
			wantConfirm: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := confirm.NewModel(tokens.MonochromeTheme(), "Proceed?", confirm.WithDefault(tt.defaultVal))
			updated, cmd := m.Update(tt.msg)
			m = updated.(confirm.Model)

			if !m.Done() {
				t.Fatal("Done() = false, want true")
			}
			if m.Cancelled() {
				t.Fatal("Cancelled() = true, want false")
			}
			if m.Value() != tt.wantValue {
				t.Fatalf("Value() = %v, want %v", m.Value(), tt.wantValue)
			}
			if m.Confirmed() != tt.wantConfirm {
				t.Fatalf("Confirmed() = %v, want %v", m.Confirmed(), tt.wantConfirm)
			}
			testutil.AssertMsg(t, cmd, confirm.DoneMsg{Value: tt.wantValue})

			// Further updates after Done are ignored
			updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyTab})
			m = updated.(confirm.Model)
			if cmd != nil || m.Value() != tt.wantValue {
				t.Fatalf("expected no-op after done, got value=%v cmd=%v", m.Value(), cmd)
			}
		})
	}
}

func TestModel_Enter(t *testing.T) {
	t.Run("default false confirmed with enter", func(t *testing.T) {
		m := confirm.NewModel(tokens.MonochromeTheme(), "Proceed?")
		updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
		m = updated.(confirm.Model)

		if !m.Done() || m.Cancelled() || m.Value() || m.Confirmed() {
			t.Fatalf("unexpected state after enter: done=%v cancelled=%v value=%v confirmed=%v",
				m.Done(), m.Cancelled(), m.Value(), m.Confirmed())
		}
		testutil.AssertMsg(t, cmd, confirm.DoneMsg{Value: false})
	})

	t.Run("navigate left then enter confirms true", func(t *testing.T) {
		m := confirm.NewModel(tokens.MonochromeTheme(), "Proceed?")
		updated, cmd := testutil.StepModel(
			m,
			testutil.KeyPress(tea.KeyLeft),
			testutil.KeyPress(tea.KeyEnter),
		)
		m = updated.(confirm.Model)

		if !m.Done() || m.Cancelled() || !m.Value() || !m.Confirmed() {
			t.Fatalf("unexpected state after left+enter: done=%v cancelled=%v value=%v confirmed=%v",
				m.Done(), m.Cancelled(), m.Value(), m.Confirmed())
		}
		testutil.AssertMsg(t, cmd, confirm.DoneMsg{Value: true})
	})

	t.Run("WithDefault true confirmed with enter", func(t *testing.T) {
		m := confirm.NewModel(tokens.MonochromeTheme(), "Proceed?", confirm.WithDefault(true))
		updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
		m = updated.(confirm.Model)

		if !m.Done() || m.Cancelled() || !m.Value() || !m.Confirmed() {
			t.Fatalf("unexpected state after enter with default true: done=%v cancelled=%v value=%v confirmed=%v",
				m.Done(), m.Cancelled(), m.Value(), m.Confirmed())
		}
		testutil.AssertMsg(t, cmd, confirm.DoneMsg{Value: true})
	})
}

func TestModel_Cancellation(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
	}{
		{name: "Ctrl+C", msg: testutil.CtrlKey('c')},
		{name: "Esc", msg: testutil.KeyPress(tea.KeyEsc)},
		{name: "InterruptMsg", msg: tea.InterruptMsg{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := confirm.NewModel(tokens.MonochromeTheme(), "Proceed?", confirm.WithDefault(true))
			updated, cmd := m.Update(tt.msg)
			m = updated.(confirm.Model)

			if !m.Cancelled() {
				t.Fatal("Cancelled() = false, want true")
			}
			if m.Done() {
				t.Fatal("Done() = true, want false")
			}
			if m.Confirmed() {
				t.Fatal("Confirmed() = true, want false")
			}
			if m.Value() {
				t.Fatal("Value() = true, want false when cancelled")
			}
			testutil.AssertMsg(t, cmd, confirm.CancelledMsg{})

			// Further updates after Cancelled are ignored
			updated, cmd = m.Update(testutil.KeyPress(tea.KeyEnter))
			m = updated.(confirm.Model)
			if cmd != nil || m.Done() {
				t.Fatalf("expected no-op after cancel, got done=%v cmd=%v", m.Done(), cmd)
			}
		})
	}
}

func TestModel_ViewMonochromeAndColor(t *testing.T) {
	mono := confirm.NewModel(tokens.MonochromeTheme(), "Delete file?")
	v := mono.View()
	testutil.AssertNoANSI(t, v.Content)

	wantFalse := "Delete file?\n  Yes  > No"
	if v.Content != wantFalse {
		t.Fatalf("monochrome view (false) mismatch:\ngot:  %q\nwant: %q", v.Content, wantFalse)
	}
	if strings.HasSuffix(v.Content, "\n") {
		t.Fatalf("view should not have trailing newline: %q", v.Content)
	}

	updated, _ := mono.Update(testutil.KeyPress(tea.KeyTab))
	mono = updated.(confirm.Model)
	vTrue := mono.View()
	testutil.AssertNoANSI(t, vTrue.Content)

	wantTrue := "Delete file?\n> Yes    No"
	if vTrue.Content != wantTrue {
		t.Fatalf("monochrome view (true) mismatch:\ngot:  %q\nwant: %q", vTrue.Content, wantTrue)
	}

	custom := confirm.NewModel(
		tokens.MonochromeTheme(),
		"",
		confirm.WithDefault(true),
		confirm.WithAffirmative("Deploy"),
		confirm.WithNegative("Cancel"),
	)
	vc := custom.View()
	testutil.AssertNoANSI(t, vc.Content)
	if vc.Content != "> Deploy    Cancel" {
		t.Fatalf("custom monochrome view mismatch:\ngot:  %q\nwant: %q", vc.Content, "> Deploy    Cancel")
	}

	// Colored dark and light themes should include ANSI color escapes
	for _, theme := range []tokens.Theme{
		tokens.ThemeForMode(tokens.ModeDark),
		tokens.ThemeForMode(tokens.ModeLight),
	} {
		colored := confirm.NewModel(theme, "Delete file?", confirm.WithDefault(true))
		cv := colored.View()
		if !strings.Contains(cv.Content, "\x1b[") {
			t.Fatalf("expected ANSI color codes for %s theme view: %q", theme.Mode, cv.Content)
		}
		if !strings.Contains(cv.Content, "Delete file?") ||
			!strings.Contains(cv.Content, "> ") ||
			!strings.Contains(cv.Content, "Yes") ||
			!strings.Contains(cv.Content, "No") {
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

func TestModel_PromptWraps(t *testing.T) {
	prompt := "Delete the production database and all of its backups?"
	var m tea.Model = confirm.NewModel(tokens.DefaultTheme(), prompt)
	m, _ = m.Update(tea.WindowSizeMsg{Width: 20, Height: 24})

	content := ansi.Strip(m.View().Content)
	for _, line := range strings.Split(content, "\n") {
		if ansi.StringWidth(line) > 20 {
			t.Fatalf("line is wider than 20 columns: %q", line)
		}
	}
	text := strings.Join(strings.Fields(content), " ")
	if want := prompt + " Yes > No"; text != want {
		t.Fatalf("view text = %q, want %q", text, want)
	}
}

// embedded is a parent program that finishes only when told to by its child.
type embedded struct {
	child confirm.Model
	got   tea.Msg
}

func (e embedded) Init() tea.Cmd { return e.child.Init() }

func (e embedded) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case confirm.DoneMsg, confirm.CancelledMsg:
		e.got = msg
		return e, tea.Quit
	}
	updated, cmd := e.child.Update(msg)
	e.child = updated.(confirm.Model)
	return e, cmd
}

func (e embedded) View() tea.View { return e.child.View() }

func TestModel_EmbeddedReportsToParent(t *testing.T) {
	for input, want := range map[string]tea.Msg{
		"\r":   confirm.DoneMsg{Value: true},
		"\x03": confirm.CancelledMsg{},
	} {
		parent := embedded{child: confirm.NewModel(tokens.MonochromeTheme(), "OK?", confirm.WithDefault(true))}
		final, _, err := testutil.RunModel(t.Context(), parent, input)
		if err != nil {
			t.Fatalf("input %q: %v", input, err)
		}
		if got := final.(embedded).got; !reflect.DeepEqual(got, want) {
			t.Errorf("input %q: parent received %#v, want %#v", input, got, want)
		}
	}
}

func TestRun_DefaultAndNavigation(t *testing.T) {
	t.Run("default false with enter", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		c := confirm.New(tokens.MonochromeTheme(), "Confirm?")
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if got {
			t.Fatal("got true, want false")
		}
	})

	t.Run("default true with enter", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		c := confirm.New(tokens.MonochromeTheme(), "Confirm?", confirm.WithDefault(true))
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !got {
			t.Fatal("got false, want true")
		}
	})

	t.Run("tab toggles to true then enter", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\t', '\r'})

		c := confirm.New(tokens.MonochromeTheme(), "Confirm?")
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !got {
			t.Fatal("got false, want true")
		}
	})

	t.Run("left arrow selects true then right arrow selects false", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte("\x1b[D\x1b[C\r"))

		c := confirm.New(tokens.MonochromeTheme(), "Confirm?")
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if got {
			t.Fatal("got true, want false")
		}
	})

	t.Run("vim h and l navigation", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte("lh\r"))

		c := confirm.New(tokens.MonochromeTheme(), "Confirm?")
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !got {
			t.Fatal("got false, want true")
		}
	})
}

func TestRun_ShortcutsAndCustomLabels(t *testing.T) {
	t.Run("y shortcut", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'y'})

		c := confirm.New(
			tokens.MonochromeTheme(),
			"Ship release?",
			confirm.WithAffirmative("Ship"),
			confirm.WithNegative("Hold"),
		)
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !got {
			t.Fatal("got false, want true")
		}
		if !strings.Contains(harness.Output(), "Ship") || !strings.Contains(harness.Output(), "Hold") {
			t.Fatalf("expected custom labels in output, got %q", harness.Output())
		}
	})

	t.Run("n shortcut", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'N'})

		c := confirm.New(tokens.MonochromeTheme(), "Ship release?", confirm.WithDefault(true))
		configureTestConfirm(t, c, harness)

		got, err := c.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if got {
			t.Fatal("got true, want false")
		}
	})
}

func TestRun_Cancellation(t *testing.T) {
	tests := []struct {
		name  string
		input []byte
	}{
		{name: "Ctrl+C", input: []byte{3}},
		{name: "Esc", input: []byte{27}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			harness := testutil.NewTUIHarness()
			harness.WriteInput(tt.input)

			c := confirm.New(tokens.MonochromeTheme(), "Proceed?", confirm.WithDefault(true))
			configureTestConfirm(t, c, harness)

			got, err := c.Run()
			if !errors.Is(err, confirm.ErrCancelled) {
				t.Fatalf("expected ErrCancelled, got %v", err)
			}
			if got {
				t.Fatal("expected false value on cancellation")
			}
		})
	}
}

func TestRun_ReadError(t *testing.T) {
	errReader := &testutil.ErroredReader{Err: fmt.Errorf("read error")}
	harness := testutil.NewTUIHarness()

	c := confirm.New(tokens.MonochromeTheme(), "Proceed?")
	c.SetInput(errReader)
	c.SetOutput(harness.Out)
	c.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)

	_, err := c.Run()
	if err == nil {
		t.Fatal("expected error, got nil")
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
	c := confirm.New(tokens.MonochromeTheme(), "Proceed?")
	c.SetInput(r)
	c.SetOutput(harness.Out)

	got, err := c.Run()
	if !errors.Is(err, confirm.ErrNotTerminal) {
		t.Fatalf("expected ErrNotTerminal, got %v", err)
	}
	if got {
		t.Fatal("expected false on ErrNotTerminal")
	}
	if harness.Output() != "" {
		t.Fatalf("expected zero output on piped input, got %q", harness.Output())
	}
}

func TestRun_NOColorOverrideAndMonochrome(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	t.Run("MonochromeTheme strips ANSI color", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		c := confirm.New(tokens.MonochromeTheme(), "Proceed?")
		configureTestConfirm(t, c, harness)

		if _, err := c.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected no foreground color ANSI sequences in monochrome output, got %q", harness.Output())
		}
	})

	t.Run("Explicit color theme overrides NO_COLOR", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		c := confirm.New(tokens.DefaultTheme(), "Proceed?")
		configureTestConfirm(t, c, harness)

		if _, err := c.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected TrueColor ANSI foreground sequences when theme.IsColor=true despite NO_COLOR=1, got %q", harness.Output())
		}
	})
}

func TestRun_NoGapAfterConfirm(t *testing.T) {
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{'y'})

	c := confirm.New(tokens.MonochromeTheme(), "Proceed?")
	configureTestConfirm(t, c, harness)

	got, err := c.Run()
	if err != nil {
		t.Fatal(err)
	}
	if !got {
		t.Fatal("got false, want true")
	}

	normalized := strings.ReplaceAll(harness.Output(), "\r\n", "\n")
	idx := strings.LastIndex(normalized, "No")
	if idx == -1 {
		t.Fatalf("missing choice line in output: %q", harness.Output())
	}
	tail := normalized[idx+len("No"):]
	if strings.Contains(tail, "\n\n") {
		t.Fatalf("unexpected stray blank line after choice line in %q", tail)
	}
	if !strings.Contains(tail, "\n\x1b[J") {
		t.Fatalf("expected newline before EraseScreenBelow so choices are not overwritten, got %q", tail)
	}
	if !strings.Contains(tail, "\x1b[?25h") {
		t.Fatalf("expected cursor to be restored on exit, got %q", tail)
	}
}

// ExampleNew demonstrates how to create a new Confirm prompt.
func ExampleNew() {
	theme := tokens.DefaultTheme()
	c := confirm.New(
		theme,
		"Deploy to production?",
		confirm.WithDefault(false),
		confirm.WithAffirmative("Deploy"),
		confirm.WithNegative("Cancel"),
	)

	if c.GetPrompt() == "Deploy to production?" && c.GetAffirmative() == "Deploy" {
		fmt.Println("Confirm created successfully")
	}
	// Output: Confirm created successfully
}

func TestConfirm_Prompt(t *testing.T) {
	c := confirm.New(tokens.MonochromeTheme(), "Deploy?")
	if got := c.Prompt(); got != "Deploy?" {
		t.Fatalf("Prompt() = %q, want %q", got, "Deploy?")
	}
}
