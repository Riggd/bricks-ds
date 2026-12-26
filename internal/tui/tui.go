// Package tui holds the Bubble Tea and Lip Gloss code shared by components.
package tui

import (
	"errors"
	"image/color"
	"io"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/tokens"
	"golang.org/x/term"
)

// Interactive is a model that the user completes or cancels.
type Interactive interface {
	tea.Model
	Done() bool
	Cancelled() bool
}

// Run runs m as a standalone program until the user finishes, and returns the
// final model. A nil out means os.Stderr. opts are applied last.
//
// It returns components.ErrNotTerminal, without writing anything, if in or out is
// a file that is not a terminal, and components.ErrCancelled if the user cancels.
func Run[M Interactive](m M, theme tokens.Theme, in io.Reader, out io.Writer, opts ...tea.ProgramOption) (M, error) {
	if f, ok := in.(*os.File); ok && !IsTerminal(f) {
		return m, components.ErrNotTerminal
	}
	if out == nil {
		out = os.Stderr
	}
	if f, ok := out.(*os.File); ok && !IsTerminal(f) {
		return m, components.ErrNotTerminal
	}

	programOpts := append([]tea.ProgramOption{
		tea.WithInput(in),
		tea.WithOutput(out),
		ColorProfileOption(theme),
	}, opts...)
	final, err := tea.NewProgram(runModel[M]{m}, programOpts...).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return m, components.ErrCancelled
	}
	if err != nil {
		return m, err
	}
	m = final.(runModel[M]).model
	if m.Cancelled() || !m.Done() {
		return m, components.ErrCancelled
	}
	return m, nil
}

// runModel adapts a model for standalone use. It quits once the user finishes,
// and ends the view with a newline because Bubble Tea clears the line that the
// cursor is on when it exits.
type runModel[M Interactive] struct {
	model M
}

func (r runModel[M]) Init() tea.Cmd {
	return r.model.Init()
}

func (r runModel[M]) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok && size.Height > 0 {
		// Leave room for the trailing line added by View.
		size.Height = max(1, size.Height-1)
		msg = size
	}
	updated, cmd := r.model.Update(msg)
	r.model = updated.(M)
	if r.model.Done() || r.model.Cancelled() {
		return r, tea.Quit
	}
	return r, cmd
}

func (r runModel[M]) View() tea.View {
	v := r.model.View()
	if v.Content != "" && !strings.HasSuffix(v.Content, "\n") {
		v.Content += "\n"
	}
	return v
}

// Send returns a command that sends msg.
func Send(msg tea.Msg) tea.Cmd {
	return func() tea.Msg { return msg }
}

// StyleFor returns a style with the given foreground color, or an empty style if
// the theme has no color.
func StyleFor(theme tokens.Theme, hexColor string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if theme.IsColor && hexColor != "" {
		s = s.Foreground(lipgloss.Color(hexColor))
	}
	return s
}

// ColorFor returns the given color, or lipgloss.NoColor if the theme has no
// color.
func ColorFor(theme tokens.Theme, hexColor string) color.Color {
	if !theme.IsColor || hexColor == "" {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(hexColor)
}

// ColorProfileOption makes a program follow the theme's color setting, which
// takes precedence over NO_COLOR.
func ColorProfileOption(theme tokens.Theme) tea.ProgramOption {
	if !theme.IsColor {
		return tea.WithColorProfile(colorprofile.ASCII)
	}
	if os.Getenv("NO_COLOR") != "" {
		// Explicit --no-color=false override while NO_COLOR is set in env.
		return tea.WithColorProfile(colorprofile.TrueColor)
	}
	return func(*tea.Program) {}
}

// Wrap breaks s into lines of at most width columns. A width of 0 or less means
// that the available width is unknown, and leaves s unchanged.
func Wrap(s string, width int) string {
	if width <= 0 {
		return s
	}
	return ansi.Wrap(s, width, "")
}

// TerminalWidth returns the number of columns of the terminal w, or 0 if w is not
// a terminal or its size is unknown.
func TerminalWidth(w io.Writer) int {
	f, ok := w.(*os.File)
	if !ok {
		return 0
	}
	width, _, err := term.GetSize(int(f.Fd()))
	if err != nil {
		return 0
	}
	return width
}

// IsTerminal reports whether w is a terminal.
func IsTerminal(w io.Writer) bool {
	f, ok := w.(*os.File)
	return ok && term.IsTerminal(int(f.Fd()))
}
