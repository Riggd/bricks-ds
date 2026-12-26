package testutil

import (
	"bytes"
	"context"
	"io"
	"reflect"
	"strings"
	"testing"
	"time"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
)

const (
	// DefaultWidth is the default terminal width used by Bubble Tea test harnesses.
	DefaultWidth = 80
	// DefaultHeight is the default terminal height used by Bubble Tea test harnesses.
	DefaultHeight = 24
	// DefaultTimeout is the default bounded context timeout for test programs.
	DefaultTimeout = 3 * time.Second
)

// ProgramHarnessOption customizes a ProgramHarness.
type ProgramHarnessOption func(*ProgramHarness)

// WithTimeout overrides the bounded execution timeout applied to test programs.
func WithTimeout(d time.Duration) ProgramHarnessOption {
	return func(h *ProgramHarness) {
		if d > 0 {
			h.timeout = d
		}
	}
}

// WithWindowSize overrides the initial window size passed to tea.WithWindowSize.
func WithWindowSize(width, height int) ProgramHarnessOption {
	return func(h *ProgramHarness) {
		if width > 0 {
			h.width = width
		}
		if height > 0 {
			h.height = height
		}
	}
}

// WithColorProfile overrides the color profile passed to tea.WithColorProfile.
// By default, ProgramHarness uses colorprofile.ASCII for deterministic plain-text tests.
func WithColorProfile(profile colorprofile.Profile) ProgramHarnessOption {
	return func(h *ProgramHarness) {
		h.colorProfile = profile
	}
}

// WithoutRenderer disables the Bubble Tea renderer for non-rendering lifecycle tests.
func WithoutRenderer() ProgramHarnessOption {
	return func(h *ProgramHarness) {
		h.withoutRenderer = true
	}
}

// WithInput overrides the input reader passed to tea.WithInput.
func WithInput(r io.Reader) ProgramHarnessOption {
	return func(h *ProgramHarness) {
		h.inOverride = r
	}
}

// WithTeaOptions appends additional Bubble Tea ProgramOptions to the harness.
func WithTeaOptions(opts ...tea.ProgramOption) ProgramHarnessOption {
	return func(h *ProgramHarness) {
		h.extraOpts = append(h.extraOpts, opts...)
	}
}

// ProgramHarness manages buffered I/O, bounded execution context, and
// deterministic terminal configuration for testing Bubble Tea v2 models.
type ProgramHarness struct {
	In  *bytes.Buffer
	Out *bytes.Buffer

	inOverride      io.Reader
	timeout         time.Duration
	width           int
	height          int
	colorProfile    colorprofile.Profile
	withoutRenderer bool
	extraOpts       []tea.ProgramOption
}

// NewProgramHarness creates a Bubble Tea v2 test harness configured with
// buffered I/O, an 80x24 window, colorprofile.ASCII, a 3s timeout, and signals disabled.
func NewProgramHarness(opts ...ProgramHarnessOption) *ProgramHarness {
	h := &ProgramHarness{
		In:           new(bytes.Buffer),
		Out:          new(bytes.Buffer),
		timeout:      DefaultTimeout,
		width:        DefaultWidth,
		height:       DefaultHeight,
		colorProfile: colorprofile.ASCII,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(h)
		}
	}
	return h
}

// WriteInput writes raw bytes to the harness input buffer.
func (h *ProgramHarness) WriteInput(b []byte) {
	h.In.Write(b)
}

// WriteString writes a string to the harness input buffer.
func (h *ProgramHarness) WriteString(s string) {
	h.In.WriteString(s)
}

// Output returns the rendered output captured in the harness output buffer.
func (h *ProgramHarness) Output() string {
	return h.Out.String()
}

// NewProgram constructs a *tea.Program wired to the harness buffers and options.
// Callers must invoke the returned cancel function when finished.
func (h *ProgramHarness) NewProgram(ctx context.Context, m tea.Model) (*tea.Program, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, h.timeout)

	in := io.Reader(h.In)
	if h.inOverride != nil {
		in = h.inOverride
	}

	teaOpts := []tea.ProgramOption{
		tea.WithContext(runCtx),
		tea.WithInput(in),
		tea.WithOutput(h.Out),
		tea.WithWindowSize(h.width, h.height),
		tea.WithColorProfile(h.colorProfile),
		tea.WithoutSignals(),
	}
	if h.withoutRenderer {
		teaOpts = append(teaOpts, tea.WithoutRenderer())
	}
	teaOpts = append(teaOpts, h.extraOpts...)

	return tea.NewProgram(m, teaOpts...), cancel
}

// Run executes the given Bubble Tea model to completion inside the harness.
func (h *ProgramHarness) Run(ctx context.Context, m tea.Model) (tea.Model, error) {
	p, cancel := h.NewProgram(ctx, m)
	defer cancel()
	return p.Run()
}

// NewTestProgram constructs a *tea.Program configured with a bounded timeout,
// the supplied input and output streams, an 80x24 window, colorprofile.ASCII,
// and tea.WithoutSignals(). Additional opts are appended and may override defaults.
func NewTestProgram(ctx context.Context, m tea.Model, in io.Reader, out io.Writer, opts ...tea.ProgramOption) (*tea.Program, context.CancelFunc) {
	if ctx == nil {
		ctx = context.Background()
	}
	runCtx, cancel := context.WithTimeout(ctx, DefaultTimeout)

	teaOpts := []tea.ProgramOption{
		tea.WithContext(runCtx),
		tea.WithInput(in),
		tea.WithOutput(out),
		tea.WithWindowSize(DefaultWidth, DefaultHeight),
		tea.WithColorProfile(colorprofile.ASCII),
		tea.WithoutSignals(),
	}
	teaOpts = append(teaOpts, opts...)

	return tea.NewProgram(m, teaOpts...), cancel
}

// RunModel runs a Bubble Tea model with the provided input string and returns
// the final model, captured output, and error.
func RunModel(ctx context.Context, m tea.Model, input string, opts ...ProgramHarnessOption) (tea.Model, string, error) {
	h := NewProgramHarness(opts...)
	if input != "" {
		h.WriteString(input)
	}
	finalModel, err := h.Run(ctx, m)
	return finalModel, h.Output(), err
}

// KeyPress builds a synthetic tea.KeyPressMsg for a special key constant
// (e.g. tea.KeyEnter, tea.KeyDown) or printable rune (e.g. 'j', 'q').
func KeyPress(code rune) tea.KeyPressMsg {
	msg := tea.KeyPressMsg{Code: code}
	if unicode.IsPrint(code) && code != tea.KeySpace {
		msg.Text = string(code)
	}
	return msg
}

// CtrlKey builds a synthetic Ctrl-modified tea.KeyPressMsg (e.g. CtrlKey('c') -> "ctrl+c").
func CtrlKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Mod: tea.ModCtrl}
}

// AltKey builds a synthetic Alt-modified tea.KeyPressMsg (e.g. AltKey('x') -> "alt+x").
func AltKey(r rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: r, Mod: tea.ModAlt}
}

// StepModel applies one or more messages sequentially to a tea.Model via Update.
// Non-nil returned commands are preserved: zero commands return nil, one command
// returns directly, and multiple commands are combined via tea.Batch.
func StepModel(m tea.Model, msgs ...tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	for _, msg := range msgs {
		var cmd tea.Cmd
		m, cmd = m.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	switch len(cmds) {
	case 0:
		return m, nil
	case 1:
		return m, cmds[0]
	default:
		return m, tea.Batch(cmds...)
	}
}

// AssertNoANSI fails the test if s contains an ASCII escape byte (0x1b),
// verifying monochrome / NO_COLOR output emits zero ANSI escape sequences.
func AssertNoANSI(t testing.TB, s string) {
	t.Helper()
	const asciiESC = 0x1b
	if idx := strings.IndexByte(s, asciiESC); idx >= 0 {
		t.Fatalf("unexpected ANSI escape sequence at byte %d in %q", idx, s)
		return
	}
}

// AssertMsg fails the test if cmd is nil or does not emit a message equal to want.
func AssertMsg(t testing.TB, cmd tea.Cmd, want tea.Msg) {
	t.Helper()
	if cmd == nil {
		t.Fatalf("expected command emitting %#v, got nil", want)
		return
	}
	if got := cmd(); !reflect.DeepEqual(got, want) {
		t.Fatalf("command emitted %#v, want %#v", got, want)
		return
	}
}

// AssertQuitCmd fails the test if cmd is nil or does not emit a tea.QuitMsg.
func AssertQuitCmd(t testing.TB, cmd tea.Cmd) {
	t.Helper()
	if cmd == nil {
		t.Fatal("expected quit command, got nil")
		return
	}
	msg := cmd()
	if !isQuitMsg(msg) {
		t.Fatalf("expected tea.QuitMsg, got %T", msg)
		return
	}
}

func isQuitMsg(msg tea.Msg) bool {
	switch m := msg.(type) {
	case tea.QuitMsg:
		return true
	case tea.BatchMsg:
		for _, c := range m {
			if c != nil && isQuitMsg(c()) {
				return true
			}
		}
	}
	return false
}
