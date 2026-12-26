#!/bin/bash
set -euo pipefail

NAME=${1:-}

if [ -z "$NAME" ]; then
	echo "Usage: $0 <component-name>" >&2
	exit 1
fi

# Go package names use neither underscores nor hyphens, so keep the word
# boundaries only for the PascalCase names of exported Go types.
WORDS=$(printf '%s' "$NAME" | tr '[:upper:]' '[:lower:]' | tr ' -' '__')
PKG_NAME=$(printf '%s' "$WORDS" | tr -d '_')
STRUCT_NAME=$(printf '%s' "$WORDS" | awk -F'_' '{for (i=1; i<=NF; i++) if ($i != "") printf "%s%s", toupper(substr($i,1,1)), substr($i,2)}')

if ! printf '%s' "$PKG_NAME" | grep -Eq '^[a-z][a-z0-9]*$'; then
	echo "Error: Component name '$NAME' must produce a valid Go package name (letters, digits, hyphens, or underscores, starting with a letter)." >&2
	exit 1
fi

case "$PKG_NAME" in
break | case | chan | const | continue | default | defer | else | fallthrough | for | func | go | goto | if | import | interface | map | package | range | return | select | struct | switch | type | var)
	echo "Error: Component name '$NAME' is a Go keyword and cannot be a package name." >&2
	exit 1
	;;
# The generated files import these packages, or Go reserves the name.
init | main | testing | testutil | tokens)
	echo "Error: Component name '$NAME' conflicts with a name that the generated code needs." >&2
	exit 1
	;;
esac

BASE_DIR="pkg/components/${PKG_NAME}"
EXAMPLES_DIR="${BASE_DIR}/examples"

if [ -d "$BASE_DIR" ]; then
	echo "Error: Component directory '$BASE_DIR' already exists." >&2
	exit 1
fi

echo "Creating Bubble Tea v2 component: ${PKG_NAME} (Struct: ${STRUCT_NAME})"

mkdir -p "$EXAMPLES_DIR"

# 1. Implementation
cat > "${BASE_DIR}/${PKG_NAME}.go" <<EOF
package ${PKG_NAME}

import (
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/internal/tui"
	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

var (
	// ErrNotTerminal is returned by Run when stdin or stderr is not a
	// terminal, for example because it is redirected. It is components.ErrNotTerminal.
	ErrNotTerminal = components.ErrNotTerminal
	// ErrCancelled is returned by Run when the user cancels interaction (e.g. via Ctrl+C).
	// It is components.ErrCancelled.
	ErrCancelled = components.ErrCancelled
)

// Variant defines the visual style of the ${PKG_NAME} component.
type Variant string

const (
	// VariantDefault is the default visual style for ${STRUCT_NAME}.
	VariantDefault Variant = "default"
)

// DoneMsg is sent by Model when the user completes the interaction.
type DoneMsg struct{}

// CancelledMsg is sent by Model when the user cancels the interaction (e.g. via Ctrl+C).
type CancelledMsg struct{}

// Model is the embeddable Bubble Tea v2 model for ${PKG_NAME}.
//
// Model sends DoneMsg or CancelledMsg once the user finishes, and then ignores
// further input. It never quits the program; that is up to the parent.
type Model struct {
	theme     tokens.Theme
	variant   Variant
	label     string
	done      bool
	cancelled bool
}

// NewModel creates a new embeddable ${PKG_NAME} Bubble Tea v2 model.
func NewModel(theme tokens.Theme, variant Variant) Model {
	if variant == "" {
		variant = VariantDefault
	}
	return Model{
		theme:   theme,
		variant: variant,
		label:   "${STRUCT_NAME}",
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
	case tea.InterruptMsg:
		m.cancelled = true
		return m, tui.Send(CancelledMsg{})
	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelled = true
			return m, tui.Send(CancelledMsg{})
		case "enter", "q":
			m.done = true
			return m, tui.Send(DoneMsg{})
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	return tea.NewView(tui.StyleFor(m.theme, m.theme.Primary).Render(m.label))
}

// Done reports whether the model completed normally.
func (m Model) Done() bool {
	return m.done
}

// Cancelled reports whether the model was cancelled by the user.
func (m Model) Cancelled() bool {
	return m.cancelled
}

// Theme returns the theme used by the model.
func (m Model) Theme() tokens.Theme {
	return m.theme
}

// Variant returns the configured component variant.
func (m Model) Variant() Variant {
	return m.variant
}

// ${STRUCT_NAME} is the standalone wrapper around Model.
type ${STRUCT_NAME} struct {
	model       Model
	in          io.Reader
	out         io.Writer
	programOpts []tea.ProgramOption
}

// New creates a new standalone ${PKG_NAME} component defaulting UI output to os.Stderr.
func New(theme tokens.Theme, variant Variant) *${STRUCT_NAME} {
	return &${STRUCT_NAME}{
		model: NewModel(theme, variant),
		in:    os.Stdin,
		out:   os.Stderr,
	}
}

// SetInput overrides the input reader used by Run.
func (c *${STRUCT_NAME}) SetInput(r io.Reader) {
	if r != nil {
		c.in = r
	}
}

// SetOutput overrides the output writer used by Run (defaults to os.Stderr).
func (c *${STRUCT_NAME}) SetOutput(w io.Writer) {
	if w != nil {
		c.out = w
	}
}

// Model returns the underlying Bubble Tea v2 Model.
func (c *${STRUCT_NAME}) Model() Model {
	return c.model
}

// Render returns the rendered view content string.
func (c *${STRUCT_NAME}) Render() string {
	return c.model.View().Content
}

// Run executes the ${PKG_NAME} component as a standalone Bubble Tea v2 program.
// It returns ErrNotTerminal or ErrCancelled when it cannot be completed.
func (c *${STRUCT_NAME}) Run() error {
	final, err := tui.Run(c.model, c.model.theme, c.in, c.out, c.programOpts...)
	c.model = final
	return err
}
EOF

# 2. Test
cat > "${BASE_DIR}/${PKG_NAME}_test.go" <<EOF
package ${PKG_NAME}_test

import (
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/pkg/components/${PKG_NAME}"
	"github.com/riggd/bricks-ds/internal/testutil"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestNewAndNewModel(t *testing.T) {
	theme := tokens.DefaultTheme()
	c := ${PKG_NAME}.New(theme, ${PKG_NAME}.VariantDefault)
	if c == nil {
		t.Fatal("New() returned nil")
	}

	m := ${PKG_NAME}.NewModel(theme, ${PKG_NAME}.VariantDefault)
	if cmd := m.Init(); cmd != nil {
		t.Fatalf("expected nil Init() cmd, got %v", cmd)
	}
	if m.Done() || m.Cancelled() {
		t.Fatal("expected fresh model to be neither done nor cancelled")
	}
	if !strings.Contains(m.View().Content, "${STRUCT_NAME}") {
		t.Fatalf("expected View().Content to contain %q, got %q", "${STRUCT_NAME}", m.View().Content)
	}
}

func TestModelUpdateAndCancel(t *testing.T) {
	m := ${PKG_NAME}.NewModel(tokens.MonochromeTheme(), ${PKG_NAME}.VariantDefault)

	updated, cmd := testutil.StepModel(m, testutil.KeyPress(tea.KeyEnter))
	doneModel := updated.(${PKG_NAME}.Model)
	if !doneModel.Done() || doneModel.Cancelled() {
		t.Fatalf("expected Done=true, Cancelled=false, got %+v", doneModel)
	}
	testutil.AssertMsg(t, cmd, ${PKG_NAME}.DoneMsg{})

	cancelled, cancelCmd := testutil.StepModel(m, testutil.CtrlKey('c'))
	cancelledModel := cancelled.(${PKG_NAME}.Model)
	if !cancelledModel.Cancelled() || cancelledModel.Done() {
		t.Fatalf("expected Cancelled=true, Done=false, got %+v", cancelledModel)
	}
	testutil.AssertMsg(t, cancelCmd, ${PKG_NAME}.CancelledMsg{})

	interrupted, interruptCmd := testutil.StepModel(m, tea.InterruptMsg{})
	if !interrupted.(${PKG_NAME}.Model).Cancelled() {
		t.Fatal("expected InterruptMsg to mark model cancelled")
	}
	testutil.AssertMsg(t, interruptCmd, ${PKG_NAME}.CancelledMsg{})
}

func TestMonochromeNoANSI(t *testing.T) {
	m := ${PKG_NAME}.NewModel(tokens.MonochromeTheme(), ${PKG_NAME}.VariantDefault)
	testutil.AssertNoANSI(t, m.View().Content)
}

func TestProgramRun(t *testing.T) {
	h := testutil.NewProgramHarness()
	h.WriteString("\r")
	c := ${PKG_NAME}.New(tokens.MonochromeTheme(), ${PKG_NAME}.VariantDefault)
	c.SetInput(h.In)
	c.SetOutput(h.Out)
	c.SetProgramOptions(tea.WithWindowSize(testutil.DefaultWidth, testutil.DefaultHeight))
	if err := c.Run(); err != nil {
		t.Fatalf("Run() error = %v", err)
	}
	if !c.Model().Done() {
		t.Fatal("expected model to complete on Enter")
	}
	if !strings.Contains(h.Output(), "${STRUCT_NAME}") {
		t.Fatalf("expected output to contain %q, got %q", "${STRUCT_NAME}", h.Output())
	}

	h = testutil.NewProgramHarness()
	h.WriteString("\x03")
	c = ${PKG_NAME}.New(tokens.MonochromeTheme(), ${PKG_NAME}.VariantDefault)
	c.SetInput(h.In)
	c.SetOutput(h.Out)
	if err := c.Run(); !errors.Is(err, ${PKG_NAME}.ErrCancelled) {
		t.Fatalf("expected ErrCancelled on ctrl+c, got %v", err)
	}
}
EOF

# 3. Export Test
cat > "${BASE_DIR}/export_test.go" <<EOF
package ${PKG_NAME}

import tea "charm.land/bubbletea/v2"

// SetProgramOptions sets additional tea.ProgramOption values for testing.
func (c *${STRUCT_NAME}) SetProgramOptions(opts ...tea.ProgramOption) {
	c.programOpts = opts
}
EOF

# 4. Example
cat > "${EXAMPLES_DIR}/main.go" <<EOF
package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/${PKG_NAME}"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.LoadFromTerminal(false)
	c := ${PKG_NAME}.New(theme, ${PKG_NAME}.VariantDefault)

	if err := c.Run(); err != nil {
		if errors.Is(err, ${PKG_NAME}.ErrCancelled) {
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
EOF

echo "Component created at ${BASE_DIR}"
