package confirm

import (
	"errors"
	"io"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/pkg/tokens"
	"golang.org/x/term"
)

var (
	// ErrNotTerminal is returned by Run when input is not an interactive
	// terminal, for example when stdin is piped.
	ErrNotTerminal = errors.New("input is not a terminal")
	// ErrCancelled is returned by Run when the user cancels confirmation (for example, Ctrl+C or Esc).
	ErrCancelled = errors.New("cancelled")
)

type config struct {
	defaultValue bool
	affirmative  string
	negative     string
}

func defaultConfig() config {
	return config{
		defaultValue: false,
		affirmative:  "Yes",
		negative:     "No",
	}
}

// Option configures a confirmation Model or standalone Confirm prompt.
type Option func(*config)

// WithDefault sets the initial boolean selection (defaults to false).
func WithDefault(v bool) Option {
	return func(c *config) {
		c.defaultValue = v
	}
}

// WithAffirmative sets the label for the affirmative (true) choice (defaults to "Yes").
func WithAffirmative(label string) Option {
	return func(c *config) {
		if label != "" {
			c.affirmative = label
		}
	}
}

// WithNegative sets the label for the negative (false) choice (defaults to "No").
func WithNegative(label string) Option {
	return func(c *config) {
		if label != "" {
			c.negative = label
		}
	}
}

// DoneMsg is sent by Model when the user makes a choice.
type DoneMsg struct {
	Value bool // true for the affirmative choice
}

// CancelledMsg is sent by Model when the user cancels confirmation (for example, Ctrl+C or Esc).
type CancelledMsg struct{}

// Model is an embeddable Bubble Tea v2 confirmation model implementing tea.Model.
//
// The prompt wraps to fit the width of the last tea.WindowSizeMsg passed to
// Update. A parent that gives the prompt only part of the screen should forward
// a message with that part's width.
//
// Model sends DoneMsg or CancelledMsg once the user finishes, and then ignores
// further input. It never quits the program; that is up to the parent.
type Model struct {
	theme       tokens.Theme
	prompt      string
	affirmative string
	negative    string
	value       bool
	width       int // available columns, or 0 if unknown
	done        bool
	cancelled   bool
}

// NewModel creates an embeddable Bubble Tea v2 confirmation model.
func NewModel(theme tokens.Theme, prompt string, opts ...Option) Model {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return Model{
		theme:       theme,
		prompt:      prompt,
		affirmative: cfg.affirmative,
		negative:    cfg.negative,
		value:       cfg.defaultValue,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.done || m.cancelled {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		return m, nil

	case tea.InterruptMsg:
		m.cancelled = true
		return m, send(CancelledMsg{})

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, send(CancelledMsg{})
		case "left", "h":
			m.value = true
			return m, nil
		case "right", "l":
			m.value = false
			return m, nil
		case "tab":
			m.value = !m.value
			return m, nil
		case "y", "Y":
			m.value = true
			m.done = true
			return m, send(DoneMsg{Value: m.value})
		case "n", "N":
			m.value = false
			m.done = true
			return m, send(DoneMsg{Value: m.value})
		case "enter":
			m.done = true
			return m, send(DoneMsg{Value: m.value})
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	var b strings.Builder
	if m.prompt != "" {
		b.WriteString(styleFor(m.theme, m.theme.Primary).Render(m.wrappedPrompt()))
		b.WriteByte('\n')
	}

	affPrefix, affColor := "  ", m.theme.Secondary
	negPrefix, negColor := "> ", m.theme.Primary
	if m.value {
		affPrefix, affColor = "> ", m.theme.Primary
		negPrefix, negColor = "  ", m.theme.Secondary
	}

	b.WriteString(affPrefix)
	b.WriteString(styleFor(m.theme, affColor).Render(m.affirmative))
	b.WriteString("  ")
	b.WriteString(negPrefix)
	b.WriteString(styleFor(m.theme, negColor).Render(m.negative))

	return tea.NewView(b.String())
}

// wrappedPrompt returns the prompt broken into lines that fit the available
// columns.
func (m Model) wrappedPrompt() string {
	if m.width <= 0 {
		return m.prompt
	}
	return ansi.Wrap(m.prompt, m.width, "")
}

// Confirmed reports whether the user completed the prompt with the affirmative choice.
func (m Model) Confirmed() bool {
	return m.done && !m.cancelled && m.value
}

// Value reports the current boolean selection, or false if cancelled.
func (m Model) Value() bool {
	if m.cancelled {
		return false
	}
	return m.value
}

// Done reports whether the user submitted a choice with Enter, y, or n.
func (m Model) Done() bool {
	return m.done
}

// Cancelled reports whether confirmation was cancelled.
func (m Model) Cancelled() bool {
	return m.cancelled
}

// Prompt returns the confirmation prompt text.
func (m Model) Prompt() string {
	return m.prompt
}

// Confirm prompts the user for a boolean yes/no confirmation.
type Confirm struct {
	theme       tokens.Theme
	prompt      string
	defaultVal  bool
	affirmative string
	negative    string
	in          io.Reader
	out         io.Writer
	opts        []tea.ProgramOption
}

// New creates a new standalone confirmation component writing UI output to os.Stderr.
func New(theme tokens.Theme, prompt string, opts ...Option) *Confirm {
	cfg := defaultConfig()
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return &Confirm{
		theme:       theme,
		prompt:      prompt,
		defaultVal:  cfg.defaultValue,
		affirmative: cfg.affirmative,
		negative:    cfg.negative,
		in:          os.Stdin,
		out:         os.Stderr,
	}
}

// Prompt returns the prompt text configured for this Confirm.
func (c *Confirm) Prompt() string {
	return c.prompt
}

// Run starts the confirmation interaction and returns the chosen boolean value.
// It returns ErrNotTerminal or ErrCancelled when no choice can be made.
func (c *Confirm) Run() (bool, error) {
	if f, ok := c.in.(*os.File); ok {
		if !term.IsTerminal(int(f.Fd())) {
			return false, ErrNotTerminal
		}
	}

	out := c.out
	if out == nil {
		out = os.Stderr
	}

	model := runModel{
		Model: NewModel(
			c.theme,
			c.prompt,
			WithDefault(c.defaultVal),
			WithAffirmative(c.affirmative),
			WithNegative(c.negative),
		),
	}

	programOpts := make([]tea.ProgramOption, 0, 3+len(c.opts))
	programOpts = append(programOpts,
		tea.WithInput(c.in),
		tea.WithOutput(out),
		colorProfileOption(c.theme),
	)
	programOpts = append(programOpts, c.opts...)

	p := tea.NewProgram(model, programOpts...)
	finalModel, err := p.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return false, ErrCancelled
	}
	if err != nil {
		return false, err
	}

	if rm, ok := finalModel.(runModel); ok {
		if rm.Cancelled() || !rm.Done() {
			return false, ErrCancelled
		}
		return rm.Value(), nil
	}

	return false, nil
}

// runModel wraps Model for standalone Confirm.Run execution so the final
// cursor rests on the line immediately below the rendered choices rather than
// on the choices line (where Bubble Tea's close-time EraseScreenBelow would
// otherwise clear the choices).
type runModel struct {
	Model
}

func (r runModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := r.Model.Update(msg)
	r.Model = updated.(Model)
	if r.Done() || r.Cancelled() {
		return r, tea.Quit
	}
	return r, cmd
}

func (r runModel) View() tea.View {
	v := r.Model.View()
	if v.Content != "" && !strings.HasSuffix(v.Content, "\n") {
		v.Content += "\n"
	}
	return v
}

func styleFor(theme tokens.Theme, hexColor string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if theme.IsColor && hexColor != "" {
		s = s.Foreground(lipgloss.Color(hexColor))
	}
	return s
}

func colorProfileOption(theme tokens.Theme) tea.ProgramOption {
	if !theme.IsColor {
		return tea.WithColorProfile(colorprofile.ASCII)
	}
	if os.Getenv("NO_COLOR") != "" {
		// Explicit --no-color=false override while NO_COLOR is set in env.
		return tea.WithColorProfile(colorprofile.TrueColor)
	}
	return func(*tea.Program) {}
}

func send(msg tea.Msg) tea.Cmd {
	return func() tea.Msg { return msg }
}
