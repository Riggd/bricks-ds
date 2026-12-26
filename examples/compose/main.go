// Command compose shows how to embed Bricks-DS components in one Bubble Tea
// program: a selector picks an environment, then a spinner runs while the parent
// model waits for the work to finish.
//
// UI goes to stderr and the result goes to stdout, so the choice can be piped:
//
//	go run ./examples/compose > choice.txt
package main

import (
	"errors"
	"fmt"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
	"golang.org/x/term"
)

type step int

const (
	stepPick step = iota
	stepDeploy
	stepDone
)

// deployedMsg reports that the simulated deployment has finished.
type deployedMsg struct{}

// deploy stands in for real work. Return your own command here.
func deploy() tea.Cmd {
	return tea.Tick(2*time.Second, func(time.Time) tea.Msg { return deployedMsg{} })
}

// model is the parent. It owns the program, decides which child is active and
// is the only one that returns tea.Quit.
type model struct {
	theme     tokens.Theme
	step      step
	picker    inputselect.Model
	spinner   spinner.Model
	env       string
	cancelled bool
}

func newModel(theme tokens.Theme) model {
	return model{
		theme: theme,
		picker: inputselect.NewModel(theme, "Deploy to which environment?",
			[]string{"staging", "production"}),
	}
}

// Init implements tea.Model.
func (m model) Init() tea.Cmd {
	return m.picker.Init()
}

// Update implements tea.Model.
func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		// The selector reports its own cancellation. Afterwards, the parent has to.
		if m.step != stepPick && (msg.String() == "ctrl+c" || msg.String() == "esc") {
			m.cancelled = true
			return m, tea.Quit
		}
	case inputselect.CancelledMsg:
		m.cancelled = true
		return m, tea.Quit
	case inputselect.DoneMsg:
		m.env = msg.Value
		m.step = stepDeploy
		m.spinner = spinner.NewModel(m.theme, spinner.VariantDots, "Deploying to "+m.env+"...")
		return m, tea.Batch(m.spinner.Init(), deploy())
	case deployedMsg:
		m.step = stepDone
		return m, tea.Quit
	}

	// Forward everything else to the active child.
	var (
		updated tea.Model
		cmd     tea.Cmd
	)
	switch m.step {
	case stepPick:
		updated, cmd = m.picker.Update(msg)
		m.picker = updated.(inputselect.Model)
	case stepDeploy:
		updated, cmd = m.spinner.Update(msg)
		m.spinner = updated.(spinner.Model)
	}
	return m, cmd
}

// View implements tea.Model.
func (m model) View() tea.View {
	if m.cancelled {
		return tea.NewView("")
	}
	switch m.step {
	case stepPick:
		return tea.NewView(m.picker.View().Content + "\n")
	case stepDeploy:
		return tea.NewView(m.spinner.View().Content + "\n")
	default:
		return tea.NewView("")
	}
}

func run(theme tokens.Theme, mgr *output.Manager) error {
	if !term.IsTerminal(int(os.Stdin.Fd())) || !term.IsTerminal(int(os.Stderr.Fd())) {
		return components.ErrNotTerminal
	}

	opts := []tea.ProgramOption{tea.WithOutput(os.Stderr)}
	if !theme.IsColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	}
	final, err := tea.NewProgram(newModel(theme), opts...).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return components.ErrCancelled
	}
	if err != nil {
		return err
	}

	m := final.(model)
	if m.cancelled || m.step != stepDone {
		return components.ErrCancelled
	}
	mgr.PrintUI(theme.Colorize("Deployed to "+m.env, theme.Success))
	return mgr.PrintData([]byte(m.env + "\n"))
}

func main() {
	err := run(tokens.LoadFromTerminal(false), output.NewManager())
	if errors.Is(err, components.ErrCancelled) {
		fmt.Fprintln(os.Stderr, "Cancelled.")
		os.Exit(130)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
