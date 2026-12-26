package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/components/badge"
	"github.com/riggd/bricks-ds/pkg/components/confirm"
	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/components/progress"
	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/components/table"
	"github.com/riggd/bricks-ds/pkg/components/textinput"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// The demo is a pretend deployment that uses every component once, all
// embedded in a single Bubble Tea program. Nothing is really deployed.

type demoStep int

const (
	stepName demoStep = iota
	stepEnv
	stepRegion
	stepConfirm
	stepBuild
	stepUpload
	stepDone
)

const (
	defaultProject = "my-cli"
	buildTime      = 1500 * time.Millisecond
	uploadInterval = 150 * time.Millisecond
	uploadIncrease = 0.1
)

// builtMsg reports that the pretend build has finished.
type builtMsg struct{}

// uploadMsg advances the pretend upload.
type uploadMsg struct{}

func build() tea.Cmd {
	return tea.Tick(buildTime, func(time.Time) tea.Msg { return builtMsg{} })
}

func upload() tea.Cmd {
	return tea.Tick(uploadInterval, func(time.Time) tea.Msg { return uploadMsg{} })
}

// demoResult is written to stdout as JSON when the demo ends.
type demoResult struct {
	Project     string `json:"project"`
	Environment string `json:"environment"`
	Region      string `json:"region"`
	Deployed    bool   `json:"deployed"`
}

type demoModel struct {
	theme     tokens.Theme
	step      demoStep
	width     int
	height    int
	answers   []string // one line for each finished step
	result    demoResult
	cancelled bool

	name    textinput.Model
	env     inputselect.Model
	region  table.Model
	confirm confirm.Model
	spinner spinner.Model
	bar     progress.Model
	percent float64
}

func newDemoModel(theme tokens.Theme) demoModel {
	return demoModel{
		theme: theme,
		name:  textinput.NewModel(theme, "Project name:", textinput.WithPlaceholder(defaultProject), textinput.WithCharLimit(40)),
	}
}

// Init implements tea.Model.
func (m demoModel) Init() tea.Cmd {
	return m.name.Init()
}

// Update implements tea.Model.
func (m demoModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.resize()
		return m, nil

	case tea.KeyPressMsg:
		// Prompts report their own cancellation. Otherwise the parent has to.
		if m.step >= stepBuild && (msg.String() == "ctrl+c" || msg.String() == "esc") {
			m.cancelled = true
			return m, tea.Quit
		}

	case textinput.CancelledMsg, inputselect.CancelledMsg, table.CancelledMsg, confirm.CancelledMsg:
		m.cancelled = true
		return m, tea.Quit

	case textinput.DoneMsg:
		m.result.Project = strings.TrimSpace(msg.Value)
		if m.result.Project == "" {
			m.result.Project = defaultProject
		}
		m.answer("Project", m.result.Project)
		m.step = stepEnv
		m.env = inputselect.NewModel(m.theme, "Deploy to which environment?",
			[]string{"preview", "staging", "production"})
		m.resize()
		return m, m.env.Init()

	case inputselect.DoneMsg:
		m.result.Environment = msg.Value
		m.answer("Environment", msg.Value)
		m.step = stepRegion
		m.region = table.NewModel(m.theme,
			[]table.Column{{Title: "Region", Width: 10}, {Title: "Location", Width: 10}, {Title: "Status", Width: 8}},
			[]table.Row{
				{"us-east-1", "Virginia", "healthy"},
				{"us-west-2", "Oregon", "degraded"},
				{"eu-west-1", "Ireland", "healthy"},
			})
		m.resize()
		return m, m.region.Init()

	case table.DoneMsg:
		m.result.Region = msg.Row[0]
		m.answer("Region", m.result.Region)
		m.step = stepConfirm
		m.confirm = confirm.NewModel(m.theme,
			fmt.Sprintf("Deploy %s to %s?", m.result.Project, m.result.Environment),
			confirm.WithDefault(true), confirm.WithAffirmative("Deploy"), confirm.WithNegative("Abort"))
		m.resize()
		return m, m.confirm.Init()

	case confirm.DoneMsg:
		if !msg.Value {
			m.step = stepDone
			return m, tea.Quit
		}
		m.step = stepBuild
		m.spinner = spinner.NewModel(m.theme, spinner.VariantDots, "Building "+m.result.Project+"...")
		return m, tea.Batch(m.spinner.Init(), build())

	case builtMsg:
		m.answer("Build", "passed")
		m.step = stepUpload
		m.bar = progress.NewModel(m.theme, progress.WithLabel("Uploading"), progress.WithWidth(40))
		m.resize()
		return m, tea.Batch(m.bar.Init(), upload())

	case uploadMsg:
		if m.percent < 1 {
			m.percent = min(1, m.percent+uploadIncrease)
			return m, tea.Batch(m.bar.SetPercent(m.percent), upload())
		}
		// Let the bar finish moving before leaving.
		if m.bar.IsAnimating() {
			return m, upload()
		}
		m.answer("Upload", "complete")
		m.result.Deployed = true
		m.step = stepDone
		return m, tea.Quit
	}

	return m.updateChild(msg)
}

// updateChild forwards msg to the component of the current step.
func (m demoModel) updateChild(msg tea.Msg) (demoModel, tea.Cmd) {
	var (
		updated tea.Model
		cmd     tea.Cmd
	)
	switch m.step {
	case stepName:
		updated, cmd = m.name.Update(msg)
		m.name = updated.(textinput.Model)
	case stepEnv:
		updated, cmd = m.env.Update(msg)
		m.env = updated.(inputselect.Model)
	case stepRegion:
		updated, cmd = m.region.Update(msg)
		m.region = updated.(table.Model)
	case stepConfirm:
		updated, cmd = m.confirm.Update(msg)
		m.confirm = updated.(confirm.Model)
	case stepBuild:
		updated, cmd = m.spinner.Update(msg)
		m.spinner = updated.(spinner.Model)
	case stepUpload:
		updated, cmd = m.bar.Update(msg)
		m.bar = updated.(progress.Model)
	}
	return m, cmd
}

// resize tells the current component how much room it has.
func (m *demoModel) resize() {
	if m.width <= 0 {
		return
	}
	if m.step == stepUpload {
		// Leave room for the label and the percentage.
		m.bar.SetWidth(max(10, min(40, m.width-16)))
		return
	}
	// The header, the answers and the hint take the other lines.
	size := tea.WindowSizeMsg{Width: m.width, Height: max(4, m.height-len(m.answers)-5)}
	updated, _ := m.updateChild(size)
	*m = updated
}

func (m *demoModel) answer(label, value string) {
	m.answers = append(m.answers, fmt.Sprintf("%s %-12s %s", m.theme.Colorize("✓", m.theme.Success), label, value))
}

// View implements tea.Model.
func (m demoModel) View() tea.View {
	var b strings.Builder
	b.WriteString(badge.New(m.theme, "BRICKS-DS", badge.VariantPrimary, badge.WithPadding(0)).Render())
	b.WriteString(" demo, nothing is really deployed\n\n")
	for _, line := range m.answers {
		b.WriteString(line + "\n")
	}
	if m.cancelled {
		return tea.NewView(b.String())
	}

	var (
		content string
		hint    string
		cursor  *tea.Cursor
	)
	switch m.step {
	case stepName:
		v := m.name.View()
		content, cursor = v.Content, v.Cursor
		hint = "textinput · enter to accept · esc to quit"
	case stepEnv:
		content = m.env.View().Content
		hint = "inputselect · ↑/↓ to move · enter to pick"
	case stepRegion:
		content = m.region.View().Content
		hint = "table · ↑/↓ to move · enter to pick"
	case stepConfirm:
		content = m.confirm.View().Content
		hint = "confirm · y/n or ←/→ · enter to answer"
	case stepBuild:
		content = m.spinner.View().Content
		hint = "spinner · esc to quit"
	case stepUpload:
		content = m.bar.View().Content
		hint = "progress · esc to quit"
	case stepDone:
		if m.result.Deployed {
			content = badge.New(m.theme, "DEPLOYED", badge.VariantSuccess, badge.WithPrefix("✓"), badge.WithPadding(0)).Render()
		} else {
			content = badge.New(m.theme, "NOT DEPLOYED", badge.VariantWarning, badge.WithPrefix("!"), badge.WithPadding(0)).Render()
		}
	}

	if cursor != nil {
		// The component's cursor is relative to its own first line.
		cursor.Y += strings.Count(b.String(), "\n")
	}
	b.WriteString(content + "\n")
	if hint != "" {
		b.WriteString("\n" + m.theme.Colorize(hint, m.theme.Secondary) + "\n")
	}

	view := tea.NewView(b.String())
	view.Cursor = cursor
	return view
}

// runDemo runs the demo on the terminal and writes its result to stdout.
func runDemo(theme tokens.Theme, mgr *output.Manager) error {
	// Bubble Tea handles signals while it owns the terminal, so that it can
	// restore it. Exiting from main's handler would leave it in raw mode.
	signal.Reset(os.Interrupt, syscall.SIGTERM)

	opts := []tea.ProgramOption{tea.WithOutput(os.Stderr)}
	if !theme.IsColor {
		opts = append(opts, tea.WithColorProfile(colorprofile.ASCII))
	} else if os.Getenv("NO_COLOR") != "" {
		// An explicit --no-color=false overrides NO_COLOR.
		opts = append(opts, tea.WithColorProfile(colorprofile.TrueColor))
	}

	final, err := tea.NewProgram(newDemoModel(theme), opts...).Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return components.ErrCancelled
	}
	if err != nil {
		return err
	}
	m := final.(demoModel)
	if m.cancelled || m.step != stepDone {
		return components.ErrCancelled
	}

	data, err := json.Marshal(m.result)
	if err != nil {
		return err
	}
	mgr.PrintUI("\nResult, written to stdout:")
	return mgr.PrintData(append(data, '\n'))
}
