package text_input_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/pkg/components/text_input"
	"github.com/riggd/bricks-ds/pkg/testutil"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func newTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func configureTestInput(t *testing.T, ti *text_input.TextInput, harness *testutil.TUIHarness) {
	t.Helper()
	ti.SetInput(harness.In)
	ti.SetOutput(harness.Out)
	ti.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)
}

func typeString(m text_input.Model, s string) text_input.Model {
	var updated tea.Model = m
	for _, r := range s {
		updated, _ = updated.Update(testutil.KeyPress(r))
	}
	return updated.(text_input.Model)
}

func TestNew(t *testing.T) {
	theme := tokens.DefaultTheme()
	ti := text_input.New(theme, "Username:")
	if ti == nil {
		t.Fatal("New returned nil")
	}
	if ti.Prompt() != "Username:" {
		t.Errorf("Prompt() = %q, want %q", ti.Prompt(), "Username:")
	}
}

func TestModel_InitAndDefaults(t *testing.T) {
	m := text_input.NewModel(
		tokens.MonochromeTheme(),
		"Name:",
		text_input.WithPlaceholder("Alice"),
		text_input.WithDefaultValue("Bob"),
	)
	if cmd := m.Init(); cmd != nil {
		t.Fatalf("expected nil Init cmd, got %v", cmd)
	}
	if m.Prompt() != "Name:" {
		t.Errorf("Prompt() = %q, want %q", m.Prompt(), "Name:")
	}
	if m.Value() != "Bob" {
		t.Errorf("Value() = %q, want %q", m.Value(), "Bob")
	}
	if m.Done() {
		t.Error("Done() should be false initially")
	}
	if m.Cancelled() {
		t.Error("Cancelled() should be false initially")
	}
	if m.Err() != nil {
		t.Errorf("Err() = %v, want nil", m.Err())
	}

	v := m.View()
	if v.Cursor == nil {
		t.Fatal("expected non-nil Cursor when focused")
	}
	if v.Cursor.Position.Y != 1 {
		t.Errorf("Cursor.Position.Y = %d, want 1", v.Cursor.Position.Y)
	}
	if v.Cursor.Color != (lipgloss.NoColor{}) {
		t.Errorf("expected lipgloss.NoColor{} for monochrome cursor, got %T", v.Cursor.Color)
	}
}

func TestModel_TypingAndPlaceholder(t *testing.T) {
	m := text_input.NewModel(
		tokens.MonochromeTheme(),
		"Email:",
		text_input.WithPlaceholder("you@example.com"),
	)

	// Placeholder visible when empty
	v := m.View()
	testutil.AssertNoANSI(t, v.Content)
	if !strings.Contains(v.Content, "Email:") || !strings.Contains(v.Content, "you@example.com") {
		t.Fatalf("expected prompt and placeholder in view, got %q", v.Content)
	}
	if strings.HasSuffix(v.Content, "\n") {
		t.Fatalf("view should not have trailing newline: %q", v.Content)
	}

	// Typing runes updates Value and replaces placeholder
	m = typeString(m, "hi")
	if m.Value() != "hi" {
		t.Fatalf("Value() = %q, want %q", m.Value(), "hi")
	}
	v = m.View()
	testutil.AssertNoANSI(t, v.Content)
	if strings.Contains(v.Content, "you@example.com") {
		t.Fatalf("placeholder should disappear once text is entered, got %q", v.Content)
	}
	if !strings.Contains(v.Content, "> hi") {
		t.Fatalf("expected typed text in view, got %q", v.Content)
	}

	// Submit with Enter
	updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(text_input.Model)
	if !m.Done() || m.Cancelled() {
		t.Fatalf("expected Done=true Cancelled=false, got done=%v cancelled=%v", m.Done(), m.Cancelled())
	}
	testutil.AssertMsg(t, cmd, text_input.DoneMsg{Value: "hi"})

	if v := m.View(); v.Cursor != nil {
		t.Fatalf("expected nil Cursor when done, got %+v", v.Cursor)
	}

	// Further updates after Done are ignored
	updated, cmd = m.Update(testutil.KeyPress('x'))
	m = updated.(text_input.Model)
	if cmd != nil || m.Value() != "hi" {
		t.Fatalf("expected no-op after done, got value=%q cmd=%v", m.Value(), cmd)
	}
}

func TestModel_CharLimit(t *testing.T) {
	m := text_input.NewModel(
		tokens.MonochromeTheme(),
		"Code:",
		text_input.WithCharLimit(4),
	)
	m = typeString(m, "abcdef")
	if m.Value() != "abcd" {
		t.Fatalf("Value() = %q, want %q (char limit 4)", m.Value(), "abcd")
	}

	// Default value should also respect CharLimit regardless of option order
	m2 := text_input.NewModel(
		tokens.MonochromeTheme(),
		"Code:",
		text_input.WithDefaultValue("123456"),
		text_input.WithCharLimit(3),
	)
	if m2.Value() != "123" {
		t.Fatalf("default value with char limit = %q, want %q", m2.Value(), "123")
	}
}

func TestModel_EchoModes(t *testing.T) {
	t.Run("WithPasswordMask", func(t *testing.T) {
		m := text_input.NewModel(
			tokens.MonochromeTheme(),
			"Password:",
			text_input.WithPasswordMask(),
		)
		m = typeString(m, "secret")
		if m.Value() != "secret" {
			t.Fatalf("Value() = %q, want %q", m.Value(), "secret")
		}
		v := m.View()
		testutil.AssertNoANSI(t, v.Content)
		if strings.Contains(v.Content, "secret") {
			t.Fatalf("masked view leaked plaintext password: %q", v.Content)
		}
		if !strings.Contains(v.Content, "******") {
			t.Fatalf("expected masked asterisks in view, got %q", v.Content)
		}
	})

	t.Run("WithEchoMode_EchoPassword_CustomChar", func(t *testing.T) {
		m := text_input.NewModel(
			tokens.MonochromeTheme(),
			"PIN:",
			text_input.WithEchoMode(textinput.EchoPassword),
			text_input.WithEchoCharacter('•'),
		)
		m = typeString(m, "1234")
		if m.Value() != "1234" {
			t.Fatalf("Value() = %q, want %q", m.Value(), "1234")
		}
		if got := m.View().Content; strings.Contains(got, "1234") || !strings.Contains(got, "••••") {
			t.Fatalf("expected '••••' mask in view, got %q", got)
		}
	})

	t.Run("WithEchoMode_EchoNone", func(t *testing.T) {
		m := text_input.NewModel(
			tokens.MonochromeTheme(),
			"Token:",
			text_input.WithEchoMode(textinput.EchoNone),
		)
		m = typeString(m, "tok")
		if m.Value() != "tok" {
			t.Fatalf("Value() = %q, want %q", m.Value(), "tok")
		}
		if got := m.View().Content; strings.Contains(got, "tok") || strings.Contains(got, "*") {
			t.Fatalf("expected hidden input in EchoNone mode, got %q", got)
		}
	})
}

func TestModel_ValidationAndRecovery(t *testing.T) {
	errTooShort := errors.New("must be at least 3 characters")
	m := text_input.NewModel(
		tokens.DefaultTheme(),
		"Name:",
		text_input.WithValidate(func(s string) error {
			if len(strings.TrimSpace(s)) < 3 {
				return errTooShort
			}
			return nil
		}),
	)

	// Type short value and press Enter -> error, stays open
	m = typeString(m, "ab")
	updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(text_input.Model)

	if cmd != nil {
		t.Fatalf("expected nil cmd on validation failure, got %v", cmd)
	}
	if m.Done() {
		t.Fatal("Done() should remain false on validation failure")
	}
	if !errors.Is(m.Err(), errTooShort) {
		t.Fatalf("Err() = %v, want %v", m.Err(), errTooShort)
	}
	v := m.View()
	if !strings.Contains(v.Content, errTooShort.Error()) {
		t.Fatalf("expected error message in view, got %q", v.Content)
	}
	if v.Cursor == nil {
		t.Fatal("expected cursor to remain active on validation error")
	}

	// Recover by typing another rune -> error clears
	m = typeString(m, "c")
	if m.Err() != nil {
		t.Fatalf("expected error to clear after editing input, got %v", m.Err())
	}
	if strings.Contains(m.View().Content, errTooShort.Error()) {
		t.Fatalf("expected error text cleared from view, got %q", m.View().Content)
	}

	// Press Enter -> succeeds
	updated, cmd = m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(text_input.Model)
	if !m.Done() {
		t.Fatal("expected Done() = true after valid submit")
	}
	if m.Err() != nil {
		t.Fatalf("expected nil Err() after valid submit, got %v", m.Err())
	}
	if m.Value() != "abc" {
		t.Fatalf("Value() = %q, want %q", m.Value(), "abc")
	}
	testutil.AssertMsg(t, cmd, text_input.DoneMsg{Value: "abc"})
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
			m := text_input.NewModel(tokens.MonochromeTheme(), "Prompt:")
			m = typeString(m, "draft")

			updated, cmd := m.Update(tt.msg)
			m = updated.(text_input.Model)

			if !m.Cancelled() {
				t.Fatal("Cancelled() = false, want true")
			}
			if m.Done() {
				t.Fatal("Done() = true, want false")
			}
			testutil.AssertMsg(t, cmd, text_input.CancelledMsg{})

			if v := m.View(); v.Cursor != nil {
				t.Fatalf("expected nil Cursor when cancelled, got %+v", v.Cursor)
			}

			// Further updates after Cancelled are ignored
			updated, cmd = m.Update(testutil.KeyPress(tea.KeyEnter))
			m = updated.(text_input.Model)
			if cmd != nil || m.Done() {
				t.Fatalf("expected no-op after cancel, got done=%v cmd=%v", m.Done(), cmd)
			}
		})
	}
}

func TestModel_ViewMonochromeAndColor(t *testing.T) {
	mono := text_input.NewModel(
		tokens.MonochromeTheme(),
		"Enter value:",
		text_input.WithPlaceholder("placeholder"),
		text_input.WithValidate(func(string) error { return errors.New("bad input") }),
	)
	updated, _ := mono.Update(testutil.KeyPress(tea.KeyEnter))
	mono = updated.(text_input.Model)

	mv := mono.View()
	testutil.AssertNoANSI(t, mv.Content)
	if !strings.Contains(mv.Content, "Enter value:") || !strings.Contains(mv.Content, "placeholder") || !strings.Contains(mv.Content, "bad input") {
		t.Fatalf("monochrome view missing expected text: %q", mv.Content)
	}

	// Colored dark and light themes should include ANSI color escapes when rendered
	for _, theme := range []tokens.Theme{
		tokens.ThemeForMode(tokens.ModeDark),
		tokens.ThemeForMode(tokens.ModeLight),
	} {
		colored := text_input.NewModel(
			theme,
			"Enter value:",
			text_input.WithDefaultValue("hello"),
			text_input.WithValidate(func(string) error { return errors.New("bad input") }),
		)
		updated, _ := colored.Update(testutil.KeyPress(tea.KeyEnter))
		colored = updated.(text_input.Model)

		cv := colored.View()
		if !strings.Contains(cv.Content, "\x1b[") {
			t.Fatalf("expected ANSI color codes for %s theme view: %q", theme.Mode, cv.Content)
		}
		if cv.AltScreen {
			t.Fatal("expected inline view (AltScreen=false)")
		}
		if cv.Cursor == nil {
			t.Fatalf("expected non-nil Cursor for active %s theme view", theme.Mode)
		}
		if cv.Cursor.Color == (lipgloss.NoColor{}) {
			t.Fatalf("expected colored cursor for %s theme", theme.Mode)
		}
	}

	// Empty prompt places cursor on Y=0
	noPrompt := text_input.NewModel(tokens.MonochromeTheme(), "")
	if npv := noPrompt.View(); npv.Cursor == nil || npv.Cursor.Position.Y != 0 {
		t.Fatalf("expected Cursor.Position.Y == 0 with empty prompt, got %+v", npv.Cursor)
	}
}

// assertFits checks that every line of the view and its cursor fit within width.
func assertFits(t *testing.T, m text_input.Model, width int) {
	t.Helper()
	v := m.View()
	lines := strings.Split(v.Content, "\n")
	for _, line := range lines {
		if got := ansi.StringWidth(line); got > width {
			t.Fatalf("line is %d columns wide, want at most %d: %q", got, width, line)
		}
	}
	if v.Cursor == nil {
		t.Fatal("expected a cursor")
	}
	if v.Cursor.X >= width {
		t.Fatalf("cursor column = %d, want less than %d", v.Cursor.X, width)
	}
	if line := ansi.Strip(lines[v.Cursor.Y]); !strings.HasPrefix(line, "> ") {
		t.Fatalf("cursor is on line %q, want the input line", line)
	}
}

func resize(m text_input.Model, width int) text_input.Model {
	updated, _ := m.Update(tea.WindowSizeMsg{Width: width, Height: 24})
	return updated.(text_input.Model)
}

func TestModel_LongValueScrolls(t *testing.T) {
	for name, char := range map[string]string{"narrow": "a", "wide": "界"} {
		t.Run(name, func(t *testing.T) {
			m := resize(text_input.NewModel(tokens.MonochromeTheme(), "Name"), 20)
			for range 50 {
				m = typeString(m, char)
				assertFits(t, m, 20)
			}
			m = typeString(m, "END")
			for _, width := range []int{20, 10, 30, 12} {
				m = resize(m, width)
				assertFits(t, m, width)
				if content := m.View().Content; !strings.Contains(content, "END") {
					t.Fatalf("end of value is not visible at width %d: %q", width, content)
				}
			}

			// Moving back to the start scrolls the other way.
			for range 53 {
				updated, _ := m.Update(testutil.KeyPress(tea.KeyLeft))
				m = updated.(text_input.Model)
				assertFits(t, m, 12)
			}
			if x := m.View().Cursor.X; x != 2 {
				t.Fatalf("cursor column at start = %d, want 2", x)
			}
			m = resize(m, 200)
			assertFits(t, m, 200)
			if content := m.View().Content; !strings.Contains(content, m.Value()) {
				t.Fatalf("whole value is not visible after growing: %q", content)
			}
		})
	}
}

func TestModel_DefaultValueAndPlaceholderFit(t *testing.T) {
	long := strings.Repeat("x", 50)
	for name, opt := range map[string]text_input.Option{
		"default value": text_input.WithDefaultValue(long),
		"placeholder":   text_input.WithPlaceholder(long),
	} {
		t.Run(name, func(t *testing.T) {
			assertFits(t, resize(text_input.NewModel(tokens.MonochromeTheme(), "", opt), 20), 20)
		})
	}
}

func TestModel_WidthIsCappedToTerminal(t *testing.T) {
	m := text_input.NewModel(tokens.MonochromeTheme(), "", text_input.WithWidth(30))
	inputWidth := func() int { return ansi.StringWidth(m.View().Content) }

	want := inputWidth()
	m = resize(m, 20)
	assertFits(t, m, 20)
	m = resize(m, 80)
	if got := inputWidth(); got != want {
		t.Fatalf("input width after growing = %d, want %d", got, want)
	}
}

func TestModel_PromptAndErrorWrap(t *testing.T) {
	m := text_input.NewModel(
		tokens.DefaultTheme(),
		"What should we call the new project?",
		text_input.WithValidate(func(string) error {
			return errors.New("a project with that name already exists")
		}),
	)
	m = resize(m, 16)
	assertFits(t, m, 16)
	updated, _ := m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(text_input.Model)
	assertFits(t, m, 16)

	words := strings.Join(strings.Fields(ansi.Strip(m.View().Content)), " ")
	for _, want := range []string{m.Prompt(), m.Err().Error()} {
		if !strings.Contains(words, want) {
			t.Errorf("view is missing %q:\n%s", want, m.View().Content)
		}
	}
}

// embedded is a parent program that finishes only when told to by its child.
type embedded struct {
	child text_input.Model
	got   tea.Msg
}

func (e embedded) Init() tea.Cmd { return e.child.Init() }

func (e embedded) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case text_input.DoneMsg, text_input.CancelledMsg:
		e.got = msg
		return e, tea.Quit
	}
	updated, cmd := e.child.Update(msg)
	e.child = updated.(text_input.Model)
	return e, cmd
}

func (e embedded) View() tea.View { return e.child.View() }

func TestModel_EmbeddedReportsToParent(t *testing.T) {
	for input, want := range map[string]tea.Msg{
		"\r":   text_input.DoneMsg{Value: "x"},
		"\x03": text_input.CancelledMsg{},
	} {
		parent := embedded{child: text_input.NewModel(tokens.MonochromeTheme(), "Name", text_input.WithDefaultValue("x"))}
		final, _, err := testutil.RunModel(t.Context(), parent, input)
		if err != nil {
			t.Fatalf("input %q: %v", input, err)
		}
		if got := final.(embedded).got; !reflect.DeepEqual(got, want) {
			t.Errorf("input %q: parent received %#v, want %#v", input, got, want)
		}
	}
}

func TestRun_Submit(t *testing.T) {
	harness := testutil.NewTUIHarness()
	harness.WriteString("hello world\r")

	ti := text_input.New(tokens.MonochromeTheme(), "Greeting:")
	configureTestInput(t, ti, harness)

	got, err := ti.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if got != "hello world" {
		t.Errorf("got %q, want %q", got, "hello world")
	}
}

func TestRun_ValidationAndRecovery(t *testing.T) {
	harness := testutil.NewTUIHarness()
	// First Enter fails validation; type "ok" then Enter succeeds.
	harness.WriteString("\rok\r")

	var attempts []string
	ti := text_input.New(
		tokens.MonochromeTheme(),
		"Required:",
		text_input.WithValidate(func(s string) error {
			attempts = append(attempts, s)
			if s == "" {
				return errors.New("required")
			}
			return nil
		}),
	)
	configureTestInput(t, ti, harness)

	got, err := ti.Run()
	if err != nil {
		t.Fatalf("Run returned error: %v", err)
	}
	if got != "ok" {
		t.Errorf("got %q, want %q", got, "ok")
	}
	if len(attempts) != 2 || attempts[0] != "" || attempts[1] != "ok" {
		t.Errorf("validation attempts = %v, want [\"\" \"ok\"]", attempts)
	}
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

			ti := text_input.New(tokens.MonochromeTheme(), "Prompt:")
			configureTestInput(t, ti, harness)

			got, err := ti.Run()
			if !errors.Is(err, text_input.ErrCancelled) {
				t.Fatalf("expected ErrCancelled, got %v", err)
			}
			if got != "" {
				t.Fatalf("expected empty value on cancel, got %q", got)
			}
		})
	}
}

func TestRun_ReadError(t *testing.T) {
	errReader := &testutil.ErroredReader{Err: fmt.Errorf("read error")}
	harness := testutil.NewTUIHarness()

	ti := text_input.New(tokens.MonochromeTheme(), "Prompt:")
	ti.SetInput(errReader)
	ti.SetOutput(harness.Out)
	ti.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)

	if _, err := ti.Run(); err == nil {
		t.Fatal("Expected error, got nil")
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
	ti := text_input.New(tokens.MonochromeTheme(), "Prompt:")
	ti.SetInput(r)
	ti.SetOutput(harness.Out)

	if _, err := ti.Run(); !errors.Is(err, text_input.ErrNotTerminal) {
		t.Errorf("Expected ErrNotTerminal, got %v", err)
	}
	if harness.Output() != "" {
		t.Errorf("Expected zero output on piped input, got %q", harness.Output())
	}
}

func TestRun_NOColorOverrideAndMonochrome(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	t.Run("MonochromeTheme strips ANSI color", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteString("test\r")

		ti := text_input.New(tokens.MonochromeTheme(), "Prompt:")
		configureTestInput(t, ti, harness)

		if _, err := ti.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected no foreground color ANSI sequences in monochrome output, got %q", harness.Output())
		}
	})

	t.Run("Explicit color theme overrides NO_COLOR", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteString("test\r")

		ti := text_input.New(tokens.DefaultTheme(), "Prompt:")
		configureTestInput(t, ti, harness)

		if _, err := ti.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected TrueColor ANSI foreground sequences when theme.IsColor=true despite NO_COLOR=1, got %q", harness.Output())
		}
	})
}

// ExampleNew demonstrates how to create a new TextInput.
func ExampleNew() {
	theme := tokens.DefaultTheme()
	ti := text_input.New(
		theme,
		"Enter your name:",
		text_input.WithPlaceholder("Jane Doe"),
	)

	if ti.Prompt() == "Enter your name:" {
		fmt.Println("TextInput created successfully")
	}
	// Output: TextInput created successfully
}
