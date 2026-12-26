package inputselect

import (
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/riggd/bricks-ds/internal/tui"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

var (
	// ErrNoOptions is returned by Run when the selector has no options.
	ErrNoOptions = errors.New("no options to select from")
	// ErrNotTerminal is returned by Run when stdin or stderr is not a
	// terminal, for example because it is redirected. It is components.ErrNotTerminal.
	ErrNotTerminal = components.ErrNotTerminal
	// ErrCancelled is returned by Run when the user cancels selection (for example, Ctrl+C or Esc).
	// It is components.ErrCancelled.
	ErrCancelled = components.ErrCancelled
)

// DoneMsg is sent by Model when the user confirms a selection.
type DoneMsg struct {
	Index int    // zero-based index of the selected option
	Value string // selected option
}

// CancelledMsg is sent by Model when the user cancels selection (for example, Ctrl+C or Esc).
type CancelledMsg struct{}

type config struct {
	selected int
}

// Option configures a selection Model or Selector.
type Option func(*config)

// WithSelected sets the zero-based index of the initially highlighted option
// (defaults to 0). An index out of range highlights the nearest option.
func WithSelected(index int) Option {
	return func(c *config) {
		c.selected = index
	}
}

// Model is an embeddable Bubble Tea v2 selection model implementing tea.Model.
//
// Options scroll and the prompt wraps to fit the size of the last
// tea.WindowSizeMsg passed to Update. A parent that gives the selector only part
// of the screen should forward a message with that part's size. All options are
// shown until a size is received.
//
// Model sends DoneMsg or CancelledMsg once the user finishes, and then ignores
// further input. It never quits the program; that is up to the parent.
type Model struct {
	theme     tokens.Theme
	prompt    string
	options   []string
	selected  int
	offset    int // index of the first visible option
	width     int // available columns, or 0 if unknown
	height    int // available lines including the prompt, or 0 if unknown
	done      bool
	cancelled bool
}

// NewModel creates an embeddable Bubble Tea v2 selection model.
func NewModel(theme tokens.Theme, prompt string, options []string, opts ...Option) Model {
	var cfg config
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}
	return Model{
		theme:    theme,
		prompt:   prompt,
		options:  slices.Clone(options),
		selected: max(0, min(cfg.selected, len(options)-1)),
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
		m.height = msg.Height
		m.scrollToSelected()
		return m, nil

	case tea.InterruptMsg:
		m.cancelled = true
		return m, tui.Send(CancelledMsg{})

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.cancelled = true
			return m, tui.Send(CancelledMsg{})
		case "enter":
			if len(m.options) > 0 {
				m.done = true
				return m, tui.Send(DoneMsg{Index: m.selected, Value: m.options[m.selected]})
			}
			return m, nil
		case "up", "k":
			if m.selected > 0 {
				m.selected--
				m.scrollToSelected()
			}
			return m, nil
		case "down", "j":
			if m.selected < len(m.options)-1 {
				m.selected++
				m.scrollToSelected()
			}
			return m, nil
		}
	}

	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	if len(m.options) == 0 {
		if m.prompt == "" {
			return tea.NewView("")
		}
		return tea.NewView(tui.StyleFor(m.theme, m.theme.Primary).Render(tui.Wrap(m.prompt, m.width)))
	}

	var b strings.Builder
	if m.prompt != "" {
		b.WriteString(tui.StyleFor(m.theme, m.theme.Primary).Render(tui.Wrap(m.prompt, m.width)))
		b.WriteByte('\n')
	}

	for i := m.offset; i < m.visibleEnd(); i++ {
		prefix := "  "
		color := m.theme.Text
		if i == m.selected {
			prefix = "> "
			color = m.theme.Primary
		}

		if i > m.offset {
			b.WriteByte('\n')
		}
		b.WriteString(prefix)
		b.WriteString(tui.StyleFor(m.theme, color).Render(m.options[i]))
	}

	return tea.NewView(b.String())
}

// optionLines returns the number of lines available for options, or 0 if there
// is no limit.
func (m Model) optionLines() int {
	if m.height <= 0 {
		return 0
	}
	lines := m.height
	if m.prompt != "" {
		lines -= lipgloss.Height(tui.Wrap(m.prompt, m.width))
	}
	return max(1, lines)
}

// visibleEnd returns the index after the last option that fits on screen.
// At least one option is always visible.
func (m Model) visibleEnd() int {
	limit := m.optionLines()
	if limit == 0 {
		return len(m.options)
	}
	end, used := m.offset, 0
	for end < len(m.options) {
		used += lipgloss.Height(m.options[end])
		if used > limit && end > m.offset {
			break
		}
		end++
	}
	return end
}

// scrollToSelected moves the visible window by as little as possible to include
// the selected option, without leaving unused lines below the last option.
func (m *Model) scrollToSelected() {
	m.offset = min(m.offset, m.selected)
	for m.offset < m.selected && m.visibleEnd() <= m.selected {
		m.offset++
	}
	for m.offset > 0 {
		prev := *m
		prev.offset--
		if prev.visibleEnd() < len(m.options) {
			break
		}
		m.offset--
	}
}

// Selected returns the currently selected option, or "" if cancelled or no options exist.
func (m Model) Selected() string {
	if m.cancelled || len(m.options) == 0 || m.selected < 0 || m.selected >= len(m.options) {
		return ""
	}
	return m.options[m.selected]
}

// Index returns the zero-based index of the currently highlighted option.
func (m Model) Index() int {
	return m.selected
}

// Done reports whether the user confirmed a selection with Enter.
func (m Model) Done() bool {
	return m.done
}

// Cancelled reports whether selection was cancelled.
func (m Model) Cancelled() bool {
	return m.cancelled
}

// Prompt returns the selector prompt text.
func (m Model) Prompt() string {
	return m.prompt
}

// Options returns a copy of the selector options.
func (m Model) Options() []string {
	return slices.Clone(m.options)
}

// Selector allows users to choose from a list of options.
type Selector struct {
	theme       tokens.Theme
	prompt      string
	options     []string
	opts        []Option
	in          io.Reader
	out         io.Writer
	programOpts []tea.ProgramOption
}

// New creates a new standalone selector component writing UI output to os.Stderr.
func New(theme tokens.Theme, prompt string, options []string, opts ...Option) *Selector {
	return &Selector{
		theme:   theme,
		prompt:  prompt,
		options: slices.Clone(options),
		opts:    slices.Clone(opts),
		in:      os.Stdin,
		out:     os.Stderr,
	}
}

// Prompt returns the prompt text configured for this Selector.
func (s *Selector) Prompt() string {
	return s.prompt
}

// Run starts the selector interaction and returns the selected option.
// It returns ErrNoOptions, ErrNotTerminal, or ErrCancelled when no choice can be made.
func (s *Selector) Run() (string, error) {
	if len(s.options) == 0 {
		return "", ErrNoOptions
	}

	model := NewModel(s.theme, s.prompt, s.options, s.opts...)
	final, err := tui.Run(model, s.theme, s.in, s.out, s.programOpts...)
	if err != nil {
		return "", err
	}
	return final.Selected(), nil
}
