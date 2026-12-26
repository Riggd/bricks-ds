package main

import (
	"fmt"
	"os"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/components/progress"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

type demoModel struct {
	bar     progress.Model
	percent float64
	done    bool
}

type stepMsg struct{}

func tickStep() tea.Cmd {
	return tea.Tick(120*time.Millisecond, func(time.Time) tea.Msg {
		return stepMsg{}
	})
}

func (m demoModel) Init() tea.Cmd {
	return tea.Batch(m.bar.Init(), tickStep())
}

func (m demoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" || msg.String() == "q" {
			return m, tea.Quit
		}
	case stepMsg:
		if m.percent >= 1.0 {
			// Let the spring animation reach the target before quitting.
			if m.bar.IsAnimating() {
				return m, tickStep()
			}
			m.done = true
			return m, tea.Quit
		}
		m.percent += 0.2
		if m.percent > 1.0 {
			m.percent = 1.0
		}
		return m, tea.Batch(m.bar.SetPercent(m.percent), tickStep())
	}
	updated, cmd := m.bar.Update(msg)
	m.bar = updated.(progress.Model)
	return m, cmd
}

func (m demoModel) View() tea.View {
	content := m.bar.View().Content
	if m.done && content != "" && !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	return tea.NewView(content)
}

func main() {
	theme := tokens.LoadFromTerminal(false)

	fmt.Fprintln(os.Stderr, "Progress Bar Showcase")
	fmt.Fprintln(os.Stderr, "---------------------")

	// 1. Synchronous *Bar stepped updates (writes UI output to os.Stderr).
	bar := progress.New(
		theme,
		progress.WithWidth(40),
		progress.WithLabel("Syncing assets"),
	)
	for i := 0; i <= 5; i++ {
		bar.Set(float64(i) / 5.0)
		time.Sleep(80 * time.Millisecond)
	}
	bar.Done()

	// 2. Solid-fill *Bar render preview.
	solidBar := progress.New(
		theme,
		progress.WithWidth(40),
		progress.WithLabel("Solid fill    "),
		progress.WithSolidFill(),
	)
	output.NewManager().PrintUI(solidBar.Render(0.75))

	// 3. Animated Bubble Tea v2 Model embedded in a parent tea.Model.
	m := demoModel{
		bar: progress.NewModel(
			theme,
			progress.WithWidth(40),
			progress.WithLabel("Deploying     "),
		),
	}
	opts := []tea.ProgramOption{
		tea.WithOutput(os.Stderr),
		tea.WithInput(nil),
	}
	if !theme.IsColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	} else if os.Getenv("NO_COLOR") != "" {
		opts = append(opts, tea.WithColorProfile(colorprofile.TrueColor))
	}
	p := tea.NewProgram(m, opts...)
	if _, err := p.Run(); err != nil {
		fmt.Fprintf(os.Stderr, "Progress demo error: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintln(os.Stderr, "Showcase complete!")
}
