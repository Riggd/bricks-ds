package progress

import (
	"io"
	"math"
	"os"
	"sync"

	bubblesprogress "charm.land/bubbles/v2/progress"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	xansi "github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/internal/ansi"
	"github.com/riggd/bricks-ds/internal/termcolor"
	"github.com/riggd/bricks-ds/internal/tui"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// minFittedWidth is the width that a Bar is not shrunk below, unless the terminal
// itself is narrower. It leaves room for the percentage and a few segments.
const minFittedWidth = 10

type config struct {
	width          int
	hasWidth       bool
	label          string
	withoutPercent bool
	solidFill      bool
	fullChar       rune
	emptyChar      rune
	hasFillChars   bool
	frequency      float64
	damping        float64
	hasSpring      bool
}

// Option configures a progress Model or Bar.
type Option func(*config)

// WithWidth sets the width of the progress bar (including percentage, if shown).
// Non-positive widths are ignored.
func WithWidth(w int) Option {
	return func(c *config) {
		if w > 0 {
			c.width = w
			c.hasWidth = true
		}
	}
}

// WithLabel sets an optional label rendered before the progress bar.
func WithLabel(label string) Option {
	return func(c *config) {
		c.label = label
	}
}

// WithoutPercentage hides the numeric percentage readout.
func WithoutPercentage() Option {
	return func(c *config) {
		c.withoutPercent = true
	}
}

// WithSolidFill disables the gradient blend and renders a solid filled bar
// using theme.Primary (when color is enabled) and full-block characters.
func WithSolidFill() Option {
	return func(c *config) {
		c.solidFill = true
	}
}

// WithFillCharacters sets custom runes for the filled and empty bar segments.
func WithFillCharacters(full, empty rune) Option {
	return func(c *config) {
		c.fullChar = full
		c.emptyChar = empty
		c.hasFillChars = true
	}
}

// WithSpringOptions customizes the spring frequency and damping used for animations.
func WithSpringOptions(frequency, damping float64) Option {
	return func(c *config) {
		c.frequency = frequency
		c.damping = damping
		c.hasSpring = true
	}
}

// Model is an embeddable Bubble Tea v2 progress bar model implementing tea.Model.
type Model struct {
	progress bubblesprogress.Model
	theme    tokens.Theme
	label    string
}

// NewModel creates an embeddable Bubble Tea v2 progress bar model styled with theme.
func NewModel(theme tokens.Theme, opts ...Option) Model {
	var cfg config
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	var bpOpts []bubblesprogress.Option
	if cfg.hasWidth {
		bpOpts = append(bpOpts, bubblesprogress.WithWidth(cfg.width))
	}
	if cfg.withoutPercent {
		bpOpts = append(bpOpts, bubblesprogress.WithoutPercentage())
	}
	if cfg.hasSpring {
		bpOpts = append(bpOpts, bubblesprogress.WithSpringOptions(cfg.frequency, cfg.damping))
	}

	if theme.IsColor {
		if cfg.solidFill {
			if theme.Primary != "" {
				bpOpts = append(bpOpts, bubblesprogress.WithColors(lipgloss.Color(theme.Primary)))
			}
			if !cfg.hasFillChars {
				bpOpts = append(bpOpts, bubblesprogress.WithFillCharacters(
					bubblesprogress.DefaultFullCharFullBlock,
					bubblesprogress.DefaultEmptyCharBlock,
				))
			}
		} else {
			switch {
			case theme.Primary != "" && theme.Accent != "":
				bpOpts = append(bpOpts, bubblesprogress.WithColors(
					lipgloss.Color(theme.Primary),
					lipgloss.Color(theme.Accent),
				))
			case theme.Primary != "":
				bpOpts = append(bpOpts, bubblesprogress.WithColors(lipgloss.Color(theme.Primary)))
			case theme.Accent != "":
				bpOpts = append(bpOpts, bubblesprogress.WithColors(lipgloss.Color(theme.Accent)))
			}
		}
	} else if !cfg.hasFillChars {
		bpOpts = append(bpOpts, bubblesprogress.WithFillCharacters(
			bubblesprogress.DefaultFullCharFullBlock,
			bubblesprogress.DefaultEmptyCharBlock,
		))
	}

	if cfg.hasFillChars {
		bpOpts = append(bpOpts, bubblesprogress.WithFillCharacters(cfg.fullChar, cfg.emptyChar))
	}

	bp := bubblesprogress.New(bpOpts...)
	if theme.IsColor {
		if theme.Primary != "" {
			bp.FullColor = lipgloss.Color(theme.Primary)
		} else if theme.Accent != "" {
			bp.FullColor = lipgloss.Color(theme.Accent)
		} else {
			bp.FullColor = lipgloss.NoColor{}
		}
		bp.EmptyColor = tui.ColorFor(theme, theme.Secondary)
		bp.PercentageStyle = tui.StyleFor(theme, theme.Secondary)
	} else {
		// Explicitly override bubbles/v2/progress default colors so monochrome /
		// NO_COLOR mode emits zero ANSI escape sequences.
		bp.FullColor = lipgloss.NoColor{}
		bp.EmptyColor = lipgloss.NoColor{}
		bp.PercentageStyle = lipgloss.NewStyle()
	}

	return Model{
		progress: bp,
		theme:    theme,
		label:    cfg.label,
	}
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return m.progress.Init()
}

// Update implements tea.Model and advances spring animation frames.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	m.progress, cmd = m.progress.Update(msg)
	return m, cmd
}

// View implements tea.Model and renders the progress bar at its current animated percentage.
func (m Model) View() tea.View {
	return tea.NewView(m.renderWithLabel(m.progress.View()))
}

// ViewAs renders a static progress bar at the specified percentage in [0, 1].
func (m Model) ViewAs(percent float64) string {
	return m.renderWithLabel(m.progress.ViewAs(percent))
}

// SetPercent sets the target percentage (clamped to [0, 1]; NaN becomes 0)
// and returns the command to drive the spring animation.
func (m *Model) SetPercent(p float64) tea.Cmd {
	return m.progress.SetPercent(p)
}

// IncrPercent increments the target percentage by v (clamped to [0, 1])
// and returns the command to drive the spring animation.
func (m *Model) IncrPercent(v float64) tea.Cmd {
	return m.progress.IncrPercent(v)
}

// DecrPercent decrements the target percentage by v (clamped to [0, 1])
// and returns the command to drive the spring animation.
func (m *Model) DecrPercent(v float64) tea.Cmd {
	return m.progress.DecrPercent(v)
}

// Percent returns the current target percentage in [0, 1].
func (m Model) Percent() float64 {
	return m.progress.Percent()
}

// SetLabel updates the label rendered before the progress bar.
func (m *Model) SetLabel(label string) {
	m.label = label
}

// Label returns the current label text.
func (m Model) Label() string {
	return m.label
}

// SetWidth updates the width of the progress bar. Non-positive widths are ignored.
func (m *Model) SetWidth(w int) {
	if w > 0 {
		m.progress.SetWidth(w)
	}
}

// Width returns the configured width of the progress bar.
func (m Model) Width() int {
	return m.progress.Width()
}

// IsAnimating reports whether the progress bar is still animating toward its target percentage.
func (m Model) IsAnimating() bool {
	return m.progress.IsAnimating()
}

// viewWithin is like ViewAs, but fits the result on a line of the given number of
// columns by shrinking the bar first and then the label.
func (m Model) viewWithin(columns int, percent float64) string {
	labelWidth := 0
	if m.label != "" {
		labelWidth = lipgloss.Width(m.label) + 1
	}
	if columns <= 0 || labelWidth+m.Width() <= columns {
		return m.ViewAs(percent)
	}

	width := min(m.Width(), max(columns-labelWidth, minFittedWidth), columns)
	m.SetWidth(width)
	m.label = xansi.Truncate(m.label, max(0, columns-width-1), "…")
	return xansi.Truncate(m.ViewAs(percent), columns, "")
}

func (m Model) renderWithLabel(bar string) string {
	if m.label == "" {
		return bar
	}
	styledLabel := tui.StyleFor(m.theme, m.theme.Text).Render(m.label)
	if bar == "" {
		return styledLabel
	}
	return styledLabel + " " + bar
}

// Bar is a synchronous, thread-safe progress bar wrapper that renders static
// single-line updates to os.Stderr.
type Bar struct {
	mu      sync.Mutex
	model   Model
	out     io.Writer
	colors  io.Writer // converts colors for out, or nil until the first Set
	percent float64
	started bool
	done    bool
}

// New creates a new standalone progress Bar writing UI output to os.Stderr.
func New(theme tokens.Theme, opts ...Option) *Bar {
	return &Bar{
		model: NewModel(theme, opts...),
		out:   os.Stderr,
	}
}

// Render returns the rendered progress bar string for the given percentage in [0, 1]
// without writing to the output stream. Unlike Set, it does not adapt colors to
// the output; print the result with output.Manager.PrintUI to do so.
func (b *Bar) Render(percent float64) string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.model.ViewAs(clampPercent(percent))
}

// Set updates the current percentage (clamped to [0, 1]) and writes a static
// single-line progress update to os.Stderr (or the configured writer), using
// the colors it supports. On a terminal that is too narrow, the bar and then the
// label are shortened to fit on one line.
func (b *Bar) Set(percent float64) {
	b.mu.Lock()
	defer b.mu.Unlock()

	p := clampPercent(percent)
	b.percent = p
	b.started = true
	b.done = false

	out := b.outputLocked()
	if b.colors == nil {
		b.colors = termcolor.NewWriter(out)
	}
	if tui.IsTerminal(out) {
		rendered := b.model.viewWithin(tui.TerminalWidth(out), p)
		_, _ = io.WriteString(b.colors, "\r"+ansi.ClearLine+rendered)
	} else {
		_, _ = io.WriteString(b.colors, b.model.ViewAs(p)+"\n")
	}
}

// Done finalizes the progress bar line so subsequent output begins on a new line.
// Calling Done before Set or calling Done multiple times is a no-op.
func (b *Bar) Done() {
	b.mu.Lock()
	defer b.mu.Unlock()

	if !b.started || b.done {
		return
	}
	b.done = true

	out := b.outputLocked()
	if tui.IsTerminal(out) {
		_, _ = io.WriteString(out, "\n")
	}
}

// Percent returns the most recent percentage set via Set.
func (b *Bar) Percent() float64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.percent
}

// SetLabel updates the label rendered before the progress bar.
func (b *Bar) SetLabel(label string) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.model.SetLabel(label)
}

// Label returns the current label text.
func (b *Bar) Label() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.model.Label()
}

// Width returns the configured width of the progress bar.
func (b *Bar) Width() int {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.model.Width()
}

func (b *Bar) outputLocked() io.Writer {
	if b.out == nil {
		return os.Stderr
	}
	return b.out
}

func clampPercent(percent float64) float64 {
	if math.IsNaN(percent) {
		return 0
	}
	return math.Max(0, math.Min(1, percent))
}
