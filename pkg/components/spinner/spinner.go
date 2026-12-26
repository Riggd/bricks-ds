package spinner

import (
	"io"
	"os"
	"sync"
	"time"

	bubblespinner "charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/tokens"
	"golang.org/x/term"
)

// SpinnerVariant defines the visual style of the spinner.
type SpinnerVariant string

const (
	VariantDots     SpinnerVariant = "dots"
	VariantLine     SpinnerVariant = "line"
	VariantMiniDots SpinnerVariant = "minidots"
	VariantPulse    SpinnerVariant = "pulse"
)

type stopMsg struct{}

// Model is an embeddable Bubble Tea v2 spinner model implementing tea.Model.
type Model struct {
	spinner  bubblespinner.Model
	theme    tokens.Theme
	variant  SpinnerVariant
	message  string
	quitting bool
}

// NewModel creates an embeddable Bubble Tea v2 spinner model.
func NewModel(theme tokens.Theme, variant SpinnerVariant, message string) Model {
	sp := bubblespinner.New(
		bubblespinner.WithSpinner(spinnerForVariant(variant)),
		bubblespinner.WithStyle(styleFor(theme, theme.Accent)),
	)
	return Model{
		spinner: sp,
		theme:   theme,
		variant: variant,
		message: message,
	}
}

// Init starts the spinner animation tick command.
func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
}

// Update advances the spinner frame on tick messages and handles quit signals.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case stopMsg:
		m.quitting = true
		return m, tea.Quit
	case tea.QuitMsg:
		m.quitting = true
		return m, nil
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
}

// View renders the current spinner frame and message.
func (m Model) View() tea.View {
	if m.quitting {
		return tea.NewView("")
	}
	content := m.spinner.View()
	if m.message != "" {
		content += " " + m.message
	}
	return tea.NewView(content)
}

// SetMessage updates the spinner message.
func (m *Model) SetMessage(msg string) {
	m.message = msg
}

// Message returns the current spinner message.
func (m Model) Message() string {
	return m.message
}

// Frames returns a copy of the spinner's animation frames.
func (m Model) Frames() []string {
	frames := make([]string, len(m.spinner.Spinner.Frames))
	copy(frames, m.spinner.Spinner.Frames)
	return frames
}

// Spinner represents a standalone terminal spinner backed by Bubble Tea v2.
// Start and Stop are safe for concurrent use.
type Spinner struct {
	mu      sync.Mutex // guards active, message, program, done, out
	theme   tokens.Theme
	variant SpinnerVariant
	frames  []string
	out     io.Writer
	active  bool
	message string
	program *tea.Program
	done    chan struct{}
}

// New creates a new standalone spinner component writing UI output to os.Stderr.
func New(theme tokens.Theme, variant SpinnerVariant) *Spinner {
	spec := spinnerForVariant(variant)
	frames := make([]string, len(spec.Frames))
	copy(frames, spec.Frames)

	return &Spinner{
		theme:   theme,
		variant: variant,
		frames:  frames,
		out:     os.Stderr,
	}
}

// Start displays the spinner with the given message in a background Bubble Tea program.
// Calling Start while already active is a no-op.
func (s *Spinner) Start(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return
	}

	out := s.out
	if out == nil {
		out = os.Stderr
	}

	model := NewModel(s.theme, s.variant, msg)
	opts := []tea.ProgramOption{
		tea.WithOutput(out),
		tea.WithInput(nil),
		tea.WithoutSignalHandler(),
		colorProfileOption(s.theme),
	}
	if !isTerminal(out) {
		opts = append(opts, tea.WithoutRenderer())
		if content := model.View().Content; content != "" {
			_, _ = io.WriteString(out, content+"\n")
		}
	}
	p := tea.NewProgram(model, opts...)

	done := make(chan struct{})
	s.message = msg
	s.active = true
	s.program = p
	s.done = done

	go func() {
		defer close(done)
		_, _ = p.Run()
	}()
}

// Stop stops the spinner, clears its output, and waits for the background
// program to finish. Calling Stop while inactive is a no-op.
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return
	}

	p := s.program
	done := s.done
	s.program = nil
	s.done = nil
	s.active = false

	p.Send(stopMsg{})
	<-done
}

// Message returns the most recent message passed to Start.
func (s *Spinner) Message() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.message
}

func spinnerForVariant(variant SpinnerVariant) bubblespinner.Spinner {
	switch variant {
	case VariantLine:
		return bubblespinner.Spinner{
			Frames: []string{"-", "\\", "|", "/"},
			FPS:    100 * time.Millisecond,
		}
	case VariantMiniDots:
		return bubblespinner.Spinner{
			Frames: []string{"⠋", "⠙", "⠚", "⠞", "⠖", "⠦", "⠴", "⠲", "⠳", "⠓"},
			FPS:    100 * time.Millisecond,
		}
	case VariantPulse:
		return bubblespinner.Spinner{
			Frames: []string{"█", "▓", "▒", "░"},
			FPS:    100 * time.Millisecond,
		}
	default: // VariantDots
		return bubblespinner.Spinner{
			Frames: []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"},
			FPS:    100 * time.Millisecond,
		}
	}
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

func isTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	if !ok {
		return false
	}
	return term.IsTerminal(int(f.Fd()))
}
