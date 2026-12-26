package textinput

import (
	"io"
	"os"
	"strings"

	bubblestextinput "charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/riggd/bricks-ds/internal/tui"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

var (
	// ErrNotTerminal is returned by Run when input is not an interactive
	// terminal, for example when stdin is piped. It is components.ErrNotTerminal.
	ErrNotTerminal = components.ErrNotTerminal
	// ErrCancelled is returned by Run when the user cancels input (for example, Ctrl+C or Esc).
	// It is components.ErrCancelled.
	ErrCancelled = components.ErrCancelled
)

// EchoMode controls how typed text is displayed.
type EchoMode int

const (
	// EchoNormal displays text as typed. This is the default.
	EchoNormal EchoMode = iota
	// EchoPassword displays a mask character in place of each character.
	EchoPassword
	// EchoNone displays nothing.
	EchoNone
)

type options struct {
	placeholder      string
	defaultValue     string
	charLimit        int
	echoMode         EchoMode
	echoCharacter    rune
	hasEchoCharacter bool
	width            int
	validate         func(string) error
}

// Option configures a textinput Model or TextInput.
type Option func(*options)

// WithPlaceholder sets the placeholder text shown when the input is empty.
func WithPlaceholder(placeholder string) Option {
	return func(o *options) {
		o.placeholder = placeholder
	}
}

// WithDefaultValue sets the initial text value of the input.
func WithDefaultValue(value string) Option {
	return func(o *options) {
		o.defaultValue = value
	}
}

// WithCharLimit sets the maximum number of characters accepted by the input.
// Zero or negative means no limit.
func WithCharLimit(limit int) Option {
	return func(o *options) {
		o.charLimit = limit
	}
}

// WithEchoMode sets the echo behavior (EchoNormal, EchoPassword, or EchoNone).
func WithEchoMode(mode EchoMode) Option {
	return func(o *options) {
		o.echoMode = mode
	}
}

// WithPasswordMask masks typed characters with '*' using EchoPassword.
func WithPasswordMask() Option {
	return func(o *options) {
		o.echoMode = EchoPassword
		if !o.hasEchoCharacter {
			o.echoCharacter = '*'
			o.hasEchoCharacter = true
		}
	}
}

// WithEchoCharacter sets the mask character used in EchoPassword mode.
func WithEchoCharacter(r rune) Option {
	return func(o *options) {
		o.echoCharacter = r
		o.hasEchoCharacter = true
	}
}

// WithWidth sets the display width of the text input field. The field is
// narrowed if it does not fit the terminal. By default it fills the terminal.
func WithWidth(width int) Option {
	return func(o *options) {
		o.width = width
	}
}

// WithValidate sets a validation function invoked when the user presses Enter.
func WithValidate(fn func(string) error) Option {
	return func(o *options) {
		o.validate = fn
	}
}

// DoneMsg is sent by Model when the user submits valid input.
type DoneMsg struct {
	Value string // submitted text
}

// CancelledMsg is sent by Model when the user cancels input (for example, Ctrl+C or Esc).
type CancelledMsg struct{}

// Model is an embeddable Bubble Tea v2 text input model implementing tea.Model.
//
// Long values scroll, and the prompt and errors wrap, to fit the width of the
// last tea.WindowSizeMsg passed to Update. A parent that gives the input only
// part of the screen should forward a message with that part's width.
//
// Model sends DoneMsg or CancelledMsg once the user finishes, and then ignores
// further input. It never quits the program; that is up to the parent.
type Model struct {
	theme     tokens.Theme
	prompt    string
	input     bubblestextinput.Model
	width     int // width set by WithWidth, or 0 to fill the available columns
	maxWidth  int // available columns, or 0 if unknown
	validate  func(string) error
	err       error
	done      bool
	cancelled bool
}

// NewModel creates an embeddable Bubble Tea v2 text input model.
func NewModel(theme tokens.Theme, prompt string, opts ...Option) Model {
	var cfg options
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	ti := bubblestextinput.New()
	ti.SetVirtualCursor(false)
	ti.SetStyles(stylesForTheme(theme))
	ti.Placeholder = cfg.placeholder
	ti.CharLimit = cfg.charLimit
	switch cfg.echoMode {
	case EchoPassword:
		ti.EchoMode = bubblestextinput.EchoPassword
	case EchoNone:
		ti.EchoMode = bubblestextinput.EchoNone
	default:
		ti.EchoMode = bubblestextinput.EchoNormal
	}
	if cfg.hasEchoCharacter {
		ti.EchoCharacter = cfg.echoCharacter
	}
	if cfg.width > 0 {
		ti.SetWidth(cfg.width)
	}
	if cfg.defaultValue != "" {
		ti.SetValue(cfg.defaultValue)
	}
	ti.Focus()

	return Model{
		theme:    theme,
		prompt:   prompt,
		input:    ti,
		width:    max(0, cfg.width),
		validate: cfg.validate,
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
		m.maxWidth = msg.Width
		m.updateWidth()
		return m, nil

	case tea.InterruptMsg:
		m.cancelled = true
		m.input.Blur()
		return m, tui.Send(CancelledMsg{})

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			m.input.Blur()
			return m, tui.Send(CancelledMsg{})

		case "enter":
			if m.validate != nil {
				if err := m.validate(m.input.Value()); err != nil {
					m.err = err
					return m, nil
				}
			}
			m.err = nil
			m.done = true
			m.input.Blur()
			return m, tui.Send(DoneMsg{Value: m.input.Value()})
		}
	}

	prevValue := m.input.Value()
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	if m.input.Value() != prevValue {
		m.err = nil
	}
	return m, cmd
}

// View implements tea.Model.
func (m Model) View() tea.View {
	var b strings.Builder
	cursorYOffset := 0
	if m.prompt != "" {
		prompt := tui.Wrap(m.prompt, m.maxWidth)
		b.WriteString(tui.StyleFor(m.theme, m.theme.Primary).Render(prompt))
		b.WriteByte('\n')
		cursorYOffset = lipgloss.Height(prompt)
	}

	b.WriteString(m.input.View())

	if err := m.Err(); err != nil {
		b.WriteByte('\n')
		b.WriteString(tui.StyleFor(m.theme, m.theme.Error).Render(tui.Wrap(err.Error(), m.maxWidth)))
	}

	v := tea.NewView(b.String())
	if !m.done && !m.cancelled {
		if c := m.input.Cursor(); c != nil {
			c.Position.Y += cursorYOffset
			if !m.theme.IsColor {
				c.Color = lipgloss.NoColor{}
			}
			v.Cursor = c
		}
	}
	return v
}

// updateWidth fits the input field to the configured width and to the available
// columns, keeping the cursor visible.
func (m *Model) updateWidth() {
	width := m.width
	if m.maxWidth > 0 {
		// The field is preceded by its prompt and followed by a cell for the cursor.
		available := max(1, m.maxWidth-lipgloss.Width(m.input.Prompt)-1)
		if width == 0 || width > available {
			width = available
		}
	}
	m.input.SetWidth(width)

	// SetWidth keeps the previously visible range, which is only recalculated
	// when the cursor leaves it.
	pos := m.input.Position()
	m.input.CursorEnd()
	m.input.SetCursor(pos)
}

// Value returns the current text in the input field.
func (m Model) Value() string {
	return m.input.Value()
}

// Done reports whether the user confirmed valid input with Enter.
func (m Model) Done() bool {
	return m.done
}

// Cancelled reports whether input was cancelled.
func (m Model) Cancelled() bool {
	return m.cancelled
}

// Err returns the current validation or input error, if any.
func (m Model) Err() error {
	if m.err != nil {
		return m.err
	}
	return m.input.Err
}

// Prompt returns the prompt text configured for the input.
func (m Model) Prompt() string {
	return m.prompt
}

// TextInput prompts the user for single-line text input in the terminal.
type TextInput struct {
	theme       tokens.Theme
	prompt      string
	opts        []Option
	in          io.Reader
	out         io.Writer
	programOpts []tea.ProgramOption
}

// New creates a new standalone TextInput component writing UI output to os.Stderr.
func New(theme tokens.Theme, prompt string, opts ...Option) *TextInput {
	clonedOpts := make([]Option, len(opts))
	copy(clonedOpts, opts)
	return &TextInput{
		theme:  theme,
		prompt: prompt,
		opts:   clonedOpts,
		in:     os.Stdin,
		out:    os.Stderr,
	}
}

// Prompt returns the prompt text configured for this TextInput.
func (t *TextInput) Prompt() string {
	return t.prompt
}

// Run starts the text input interaction and returns the submitted value.
// It returns ErrNotTerminal or ErrCancelled when input cannot be completed.
func (t *TextInput) Run() (string, error) {
	model := NewModel(t.theme, t.prompt, t.opts...)
	final, err := tui.Run(model, t.theme, t.in, t.out, t.programOpts...)
	if err != nil {
		return "", err
	}
	return final.Value(), nil
}

func stylesForTheme(theme tokens.Theme) bubblestextinput.Styles {
	return bubblestextinput.Styles{
		Focused: bubblestextinput.StyleState{
			Text:        tui.StyleFor(theme, theme.Text),
			Placeholder: tui.StyleFor(theme, theme.Secondary),
			Suggestion:  tui.StyleFor(theme, theme.Secondary),
			Prompt:      tui.StyleFor(theme, theme.Primary),
		},
		Blurred: bubblestextinput.StyleState{
			Text:        tui.StyleFor(theme, theme.Text),
			Placeholder: tui.StyleFor(theme, theme.Secondary),
			Suggestion:  tui.StyleFor(theme, theme.Secondary),
			Prompt:      tui.StyleFor(theme, theme.Secondary),
		},
		Cursor: bubblestextinput.CursorStyle{
			Color: tui.ColorFor(theme, theme.Primary),
			Shape: tea.CursorBar,
			Blink: true,
		},
	}
}
