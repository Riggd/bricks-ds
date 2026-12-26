package tui_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/internal/tui"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/components/confirm"
	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/components/table"
	"github.com/riggd/bricks-ds/pkg/components/textinput"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

type model struct {
	sized           chan struct{} // closed when the size is received
	height          int
	done, cancelled bool
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.height = msg.Height
		close(m.sized)
	case tea.KeyPressMsg:
		m.done = msg.String() == "enter"
		m.cancelled = msg.String() == "ctrl+c"
	}
	return m, nil
}

func (m model) View() tea.View  { return tea.NewView("view") }
func (m model) Done() bool      { return m.done }
func (m model) Cancelled() bool { return m.cancelled }

func TestRun(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input string
		want  error
	}{
		{"done", "x\r", nil},
		{"cancelled", "x\x03", components.ErrCancelled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// The size and input are sent concurrently, so hold the input back
			// until the model has its size.
			sized := make(chan struct{})
			in, keys := io.Pipe()
			go func() {
				<-sized
				_, _ = io.WriteString(keys, tc.input)
			}()
			var out bytes.Buffer
			m, err := tui.Run(model{sized: sized}, tokens.MonochromeTheme(), in, &out,
				tea.WithContext(t.Context()), tea.WithWindowSize(80, 24), tea.WithoutSignals())
			if !errors.Is(err, tc.want) {
				t.Fatalf("Run() error = %v, want %v", err, tc.want)
			}
			if m.done != (tc.want == nil) {
				t.Errorf("done = %v with error %v", m.done, err)
			}
			if m.height != 23 {
				t.Errorf("model height = %d, want 23 (one line reserved)", m.height)
			}
			if !strings.Contains(out.String(), "view") {
				t.Errorf("view not rendered: %q", out.String())
			}
		})
	}
}

func TestRun_NotTerminal(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _, _ = r.Close(), w.Close() }()

	var out bytes.Buffer
	if _, err := tui.Run(model{}, tokens.MonochromeTheme(), r, &out); !errors.Is(err, components.ErrNotTerminal) {
		t.Fatalf("Run() with piped input: error = %v, want ErrNotTerminal", err)
	}
	if _, err := tui.Run(model{}, tokens.MonochromeTheme(), strings.NewReader(""), w); !errors.Is(err, components.ErrNotTerminal) {
		t.Fatalf("Run() with piped output: error = %v, want ErrNotTerminal", err)
	}
	if out.Len() != 0 {
		t.Fatalf("unexpected output: %q", out.String())
	}
}

func TestComponentsShareErrors(t *testing.T) {
	for name, errs := range map[string][2]error{
		"confirm":     {confirm.ErrCancelled, confirm.ErrNotTerminal},
		"inputselect": {inputselect.ErrCancelled, inputselect.ErrNotTerminal},
		"table":       {table.ErrCancelled, table.ErrNotTerminal},
		"textinput":   {textinput.ErrCancelled, textinput.ErrNotTerminal},
	} {
		if !errors.Is(errs[0], components.ErrCancelled) {
			t.Errorf("%s.ErrCancelled is not components.ErrCancelled", name)
		}
		if !errors.Is(errs[1], components.ErrNotTerminal) {
			t.Errorf("%s.ErrNotTerminal is not components.ErrNotTerminal", name)
		}
	}
}
