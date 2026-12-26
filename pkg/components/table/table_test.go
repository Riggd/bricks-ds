package table_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/internal/testutil"
	"github.com/riggd/bricks-ds/pkg/components/table"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func sampleColumns() []table.Column {
	return []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Service", Width: 12},
		{Title: "Status", Width: 8},
	}
}

func sampleRows() []table.Row {
	return []table.Row{
		{"1", "api-gateway", "healthy"},
		{"2", "auth-worker", "degraded"},
		{"3", "billing-db", "healthy"},
		{"4", "cache-node", "offline"},
	}
}

func newTestContext(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	t.Cleanup(cancel)
	return ctx
}

func configureTestTable(t *testing.T, tbl *table.Table, harness *testutil.TUIHarness) {
	t.Helper()
	tbl.SetInput(harness.In)
	tbl.SetOutput(harness.Out)
	tbl.SetProgramOptions(
		tea.WithContext(newTestContext(t)),
		tea.WithWindowSize(80, 24),
		tea.WithoutSignals(),
	)
}

func TestNewModel(t *testing.T) {
	cols := sampleColumns()
	rows := sampleRows()
	m := table.NewModel(tokens.MonochromeTheme(), cols, rows)

	if cmd := m.Init(); cmd != nil {
		t.Fatalf("expected nil Init cmd, got %v", cmd)
	}
	if m.Cursor() != 0 {
		t.Errorf("Cursor() = %d, want 0", m.Cursor())
	}
	if !m.Focused() {
		t.Error("Focused() = false, want true by default")
	}
	if m.Done() {
		t.Error("Done() = true, want false initially")
	}
	if m.Cancelled() {
		t.Error("Cancelled() = true, want false initially")
	}
	if got := m.SelectedRow(); !slices.Equal(got, rows[0]) {
		t.Errorf("SelectedRow() = %v, want %v", got, rows[0])
	}

	// Mutating caller slices or returned defensive copies must not affect model.
	cols[0].Title = "MUTATED"
	rows[0][1] = "MUTATED"
	if got := m.Columns()[0].Title; got != "ID" {
		t.Errorf("Columns()[0].Title = %q, want %q", got, "ID")
	}
	if got := m.Rows()[0][1]; got != "api-gateway" {
		t.Errorf("Rows()[0][1] = %q, want %q", got, "api-gateway")
	}
	sel := m.SelectedRow()
	sel[1] = "MUTATED"
	if got := m.SelectedRow()[1]; got != "api-gateway" {
		t.Errorf("SelectedRow() did not return defensive copy; got %q", got)
	}
}

func TestModel_Options(t *testing.T) {
	cols := sampleColumns()
	rows := sampleRows()

	t.Run("WithFocused(false)", func(t *testing.T) {
		m := table.NewModel(tokens.MonochromeTheme(), cols, rows, table.WithFocused(false))
		if m.Focused() {
			t.Fatal("Focused() = true, want false")
		}

		// Navigation and Enter are ignored while blurred.
		updated, cmd := m.Update(testutil.KeyPress(tea.KeyDown))
		m = updated.(table.Model)
		if cmd != nil || m.Cursor() != 0 {
			t.Fatalf("expected blurred table to ignore KeyDown; cursor=%d cmd=%v", m.Cursor(), cmd)
		}

		updated, cmd = m.Update(testutil.KeyPress(tea.KeyEnter))
		m = updated.(table.Model)
		if cmd != nil || m.Done() {
			t.Fatalf("expected blurred table to ignore Enter; done=%v cmd=%v", m.Done(), cmd)
		}

		// Focusing re-enables interaction.
		m.Focus()
		if !m.Focused() {
			t.Fatal("Focused() = false after Focus()")
		}
		updated, _ = m.Update(testutil.KeyPress('j'))
		m = updated.(table.Model)
		if m.Cursor() != 1 {
			t.Fatalf("Cursor() = %d, want 1 after Focus()", m.Cursor())
		}

		m.Blur()
		if m.Focused() {
			t.Fatal("Focused() = true after Blur()")
		}
	})

	t.Run("WithHeight and WithWidth", func(t *testing.T) {
		m := table.NewModel(tokens.MonochromeTheme(), cols, rows, table.WithHeight(4), table.WithWidth(20))
		rendered := m.Render()
		lines := strings.Split(rendered, "\n")
		if len(lines) != 4 {
			t.Fatalf("expected 4 lines (2 header + 2 rows) with WithHeight(4), got %d:\n%s", len(lines), rendered)
		}
		if strings.Contains(rendered, "billing-db") {
			t.Fatalf("expected row 3 to be outside 2-row viewport, got:\n%s", rendered)
		}
	})
}

func TestModel_NavigationAndBounds(t *testing.T) {
	m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), sampleRows())

	// Clamp at top.
	for _, msg := range []tea.Msg{
		testutil.KeyPress(tea.KeyUp),
		testutil.KeyPress('k'),
	} {
		updated, cmd := m.Update(msg)
		m = updated.(table.Model)
		if cmd != nil {
			t.Fatalf("unexpected cmd on clamped up: %v", cmd)
		}
		if m.Cursor() != 0 {
			t.Fatalf("Cursor() = %d, want 0", m.Cursor())
		}
	}

	// Move down with KeyDown and 'j'.
	updated, cmd := m.Update(testutil.KeyPress(tea.KeyDown))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 1 {
		t.Fatalf("after KeyDown: cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	updated, cmd = m.Update(testutil.KeyPress('j'))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 2 {
		t.Fatalf("after 'j': cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	// Jump to bottom with 'G' and 'end', clamp at last row.
	updated, cmd = m.Update(testutil.KeyPress('G'))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 3 {
		t.Fatalf("after 'G': cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	for _, msg := range []tea.Msg{
		testutil.KeyPress(tea.KeyDown),
		testutil.KeyPress('j'),
		testutil.KeyPress(tea.KeyEnd),
	} {
		updated, cmd = m.Update(msg)
		m = updated.(table.Model)
		if cmd != nil || m.Cursor() != 3 {
			t.Fatalf("after clamped bottom (%v): cursor=%d cmd=%v", msg, m.Cursor(), cmd)
		}
	}

	// Move up with 'k' and KeyUp.
	updated, cmd = m.Update(testutil.KeyPress('k'))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 2 {
		t.Fatalf("after 'k': cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	updated, cmd = m.Update(testutil.KeyPress(tea.KeyUp))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 1 {
		t.Fatalf("after KeyUp: cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	// Jump to top with 'g' and 'home'.
	updated, cmd = m.Update(testutil.KeyPress('g'))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 0 {
		t.Fatalf("after 'g': cursor=%d cmd=%v", m.Cursor(), cmd)
	}

	updated, _ = m.Update(testutil.KeyPress('G'))
	m = updated.(table.Model)
	updated, cmd = m.Update(testutil.KeyPress(tea.KeyHome))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 0 {
		t.Fatalf("after KeyHome: cursor=%d cmd=%v", m.Cursor(), cmd)
	}
}

func TestModel_Confirm(t *testing.T) {
	rows := sampleRows()
	m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), rows)

	updated, _ := m.Update(testutil.KeyPress(tea.KeyDown))
	m = updated.(table.Model)

	updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(table.Model)

	if !m.Done() {
		t.Fatal("Done() = false, want true")
	}
	if m.Cancelled() {
		t.Fatal("Cancelled() = true, want false")
	}
	if got := m.SelectedRow(); !slices.Equal(got, rows[1]) {
		t.Fatalf("SelectedRow() = %v, want %v", got, rows[1])
	}
	testutil.AssertMsg(t, cmd, table.DoneMsg{Index: 1, Row: rows[1]})

	// Further updates after Done are ignored.
	updated, cmd = m.Update(testutil.KeyPress(tea.KeyUp))
	m = updated.(table.Model)
	if cmd != nil || m.Cursor() != 1 {
		t.Fatalf("expected no-op after done, got cursor=%d cmd=%v", m.Cursor(), cmd)
	}
}

func TestModel_Cancellation(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.Msg
	}{
		{name: "Ctrl+C", msg: testutil.CtrlKey('c')},
		{name: "Esc", msg: testutil.KeyPress(tea.KeyEsc)},
		{name: "InterruptMsg", msg: tea.InterruptMsg{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
			updated, cmd := m.Update(tt.msg)
			m = updated.(table.Model)

			if !m.Cancelled() {
				t.Fatal("Cancelled() = false, want true")
			}
			if m.Done() {
				t.Fatal("Done() = true, want false")
			}
			if m.SelectedRow() != nil {
				t.Fatalf("SelectedRow() = %v, want nil", m.SelectedRow())
			}
			testutil.AssertMsg(t, cmd, table.CancelledMsg{})

			// Further updates after Cancelled are ignored.
			updated, cmd = m.Update(testutil.KeyPress(tea.KeyEnter))
			m = updated.(table.Model)
			if cmd != nil || m.Done() {
				t.Fatalf("expected no-op after cancel, got done=%v cmd=%v", m.Done(), cmd)
			}
		})
	}
}

func TestModel_EmptyRowsAndSetRows(t *testing.T) {
	m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), nil)
	if m.SelectedRow() != nil {
		t.Fatalf("SelectedRow() = %v, want nil", m.SelectedRow())
	}

	updated, cmd := m.Update(testutil.KeyPress(tea.KeyEnter))
	m = updated.(table.Model)
	if cmd != nil || m.Done() {
		t.Fatalf("expected Enter on empty rows to be no-op, got done=%v cmd=%v", m.Done(), cmd)
	}

	// Render with zero rows shows headers without trailing newline or ANSI codes.
	rendered := m.Render()
	testutil.AssertNoANSI(t, rendered)
	if !strings.Contains(rendered, "ID") || !strings.Contains(rendered, "Service") {
		t.Fatalf("expected column headers in empty table render, got %q", rendered)
	}
	if strings.HasSuffix(rendered, "\n") {
		t.Fatalf("render should not have trailing newline: %q", rendered)
	}

	// Populate rows dynamically via SetRows.
	newRows := sampleRows()[:2]
	m.SetRows(newRows)
	if len(m.Rows()) != 2 {
		t.Fatalf("len(Rows()) = %d, want 2", len(m.Rows()))
	}
	if got := m.SelectedRow(); !slices.Equal(got, newRows[0]) {
		t.Fatalf("SelectedRow() = %v, want %v", got, newRows[0])
	}
	afterRender := m.Render()
	if !strings.Contains(afterRender, "api-gateway") || !strings.Contains(afterRender, "auth-worker") {
		t.Fatalf("expected dynamically added rows in render, got:\n%s", afterRender)
	}
}

func TestRender_MonochromeAndColor(t *testing.T) {
	cols := sampleColumns()
	rows := sampleRows()

	t.Run("Monochrome zero ANSI", func(t *testing.T) {
		m := table.NewModel(tokens.MonochromeTheme(), cols, rows)
		v := m.View()
		testutil.AssertNoANSI(t, v.Content)

		tbl := table.New(tokens.MonochromeTheme(), cols, rows)
		static := tbl.Render()
		testutil.AssertNoANSI(t, static)

		// The interactive view is the static table plus the selection gutter.
		var gutter, body []string
		for _, line := range strings.Split(v.Content, "\n") {
			gutter = append(gutter, line[:2])
			body = append(body, line[2:])
		}
		if got := strings.Join(body, "\n"); got != static {
			t.Fatalf("Model.View() without gutter != Table.Render():\nmodel:\n%s\ntable:\n%s", got, static)
		}
		if want := []string{"  ", "  ", "> ", "  ", "  ", "  "}; !slices.Equal(gutter, want) {
			t.Fatalf("gutter = %q, want %q", gutter, want)
		}
		if strings.HasSuffix(static, "\n") {
			t.Fatalf("static render should not end with newline: %q", static)
		}
		for _, want := range []string{"ID", "Service", "Status", "api-gateway", "auth-worker", "billing-db", "cache-node"} {
			if !strings.Contains(static, want) {
				t.Fatalf("static render missing %q:\n%s", want, static)
			}
		}
	})

	t.Run("Color dark and light themes", func(t *testing.T) {
		for _, theme := range []tokens.Theme{
			tokens.ThemeForMode(tokens.ModeDark),
			tokens.ThemeForMode(tokens.ModeLight),
		} {
			m := table.NewModel(theme, cols, rows)
			v := m.View()
			if !strings.Contains(v.Content, "\x1b[") {
				t.Fatalf("expected ANSI color codes for %s theme view: %q", theme.Mode, v.Content)
			}
			if v.AltScreen {
				t.Fatal("expected inline view (AltScreen=false)")
			}
			if v.Cursor != nil {
				t.Fatal("expected hidden cursor (Cursor=nil)")
			}
			if strings.HasSuffix(v.Content, "\n") {
				t.Fatalf("colored view should not have trailing newline: %q", v.Content)
			}

			tbl := table.New(theme, cols, rows)
			static := tbl.Render()
			if !strings.Contains(static, "\x1b[") {
				t.Fatalf("expected ANSI color codes for %s theme static render: %q", theme.Mode, static)
			}
			for _, want := range []string{"ID", "Service", "Status", "api-gateway", "cache-node"} {
				if !strings.Contains(static, want) {
					t.Fatalf("colored static render missing %q:\n%s", want, static)
				}
			}
		}
	})
}

// markedLines returns the rendered lines that carry the selection marker.
func markedLines(rendered string) []string {
	var marked []string
	for _, line := range strings.Split(ansi.Strip(rendered), "\n") {
		if strings.HasPrefix(line, "> ") {
			marked = append(marked, line)
		}
	}
	return marked
}

func TestRender_MarkerFollowsSelection(t *testing.T) {
	var rows []table.Row
	for i := range 30 {
		rows = append(rows, table.Row{fmt.Sprint(i), fmt.Sprintf("svc-%02d", i), "healthy"})
	}

	for _, theme := range []tokens.Theme{
		tokens.MonochromeTheme(),
		tokens.ThemeForMode(tokens.ModeDark),
		tokens.ThemeForMode(tokens.ModeLight),
	} {
		m := table.NewModel(theme, sampleColumns(), rows, table.WithHeight(7))
		check := func() {
			t.Helper()
			marked := markedLines(m.Render())
			if want := rows[m.Cursor()][1]; len(marked) != 1 || !strings.Contains(marked[0], want) {
				t.Fatalf("marked lines = %q, want exactly one containing %q", marked, want)
			}
		}

		check()
		// Scroll past both ends of the viewport and back.
		for _, key := range []rune{tea.KeyDown, tea.KeyUp} {
			for range len(rows) {
				updated, _ := m.Update(testutil.KeyPress(key))
				m = updated.(table.Model)
				check()
			}
		}
	}
}

func TestModel_FitsTerminalHeight(t *testing.T) {
	var rows []table.Row
	for i := range 30 {
		rows = append(rows, table.Row{fmt.Sprint(i), fmt.Sprintf("svc-%02d", i), "healthy"})
	}

	for name, opts := range map[string][]table.Option{
		"default height":  nil,
		"explicit height": {table.WithHeight(40)},
	} {
		t.Run(name, func(t *testing.T) {
			m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), rows, opts...)
			full := m.Render()
			update := func(msg tea.Msg, height int) {
				t.Helper()
				updated, _ := m.Update(msg)
				m = updated.(table.Model)
				content := m.Render()
				if lines := strings.Count(content, "\n") + 1; lines > height {
					t.Fatalf("view has %d lines, want at most %d:\n%s", lines, height, content)
				}
				if marked := markedLines(content); len(marked) != 1 || !strings.Contains(marked[0], rows[m.Cursor()][1]) {
					t.Fatalf("marked lines = %q, want row %d", marked, m.Cursor())
				}
			}

			update(tea.WindowSizeMsg{Width: 80, Height: 10}, 10)
			for range 15 {
				update(testutil.KeyPress(tea.KeyDown), 10)
			}
			update(tea.WindowSizeMsg{Width: 80, Height: 6}, 6)
			for range 15 {
				update(testutil.KeyPress(tea.KeyUp), 6)
			}
			update(tea.WindowSizeMsg{Width: 80, Height: 60}, 60)
			if got := m.Render(); got != full {
				t.Fatalf("table did not return to full height:\n%s\nwant:\n%s", got, full)
			}
		})
	}

	t.Run("rows added after resize", func(t *testing.T) {
		m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), nil)
		updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 8})
		m = updated.(table.Model)
		m.SetRows(rows)
		if lines := strings.Count(m.Render(), "\n") + 1; lines != 8 {
			t.Fatalf("view has %d lines, want 8:\n%s", lines, m.Render())
		}
		if got := m.SelectedRow(); !slices.Equal(got, rows[0]) {
			t.Fatalf("SelectedRow() = %v, want %v", got, rows[0])
		}
	})
}

func TestRender_SelectedRowUsesOneStyle(t *testing.T) {
	m := table.NewModel(tokens.DefaultTheme(), sampleColumns(), sampleRows())
	for _, line := range strings.Split(m.Render(), "\n") {
		if !strings.HasPrefix(ansi.Strip(line), "> ") {
			continue
		}
		// One sequence opens the row's style and one resets it; more would mean
		// that cell styles override the selection color.
		if got := strings.Count(line, "\x1b["); got != 2 {
			t.Fatalf("selected row has %d escape sequences, want 2: %q", got, line)
		}
		return
	}
	t.Fatal("no selected row in render")
}

func TestRender_BlurHidesMarkerWithoutShifting(t *testing.T) {
	m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
	focused := m.Render()

	m.Blur()
	blurred := m.Render()
	if marked := markedLines(blurred); marked != nil {
		t.Fatalf("blurred table has marked lines: %q", marked)
	}
	if want := strings.Replace(focused, "> ", "  ", 1); blurred != want {
		t.Fatalf("Blur() shifted the layout:\ngot:\n%s\nwant:\n%s", blurred, want)
	}

	m.Focus()
	if got := m.Render(); got != focused {
		t.Fatalf("Focus() after Blur() = \n%s\nwant:\n%s", got, focused)
	}
}

func TestRender_WidthExcludesGutter(t *testing.T) {
	m := table.NewModel(tokens.MonochromeTheme(), sampleColumns(), sampleRows(), table.WithWidth(10))
	lines := strings.Split(m.Render(), "\n")
	for _, line := range lines[2:] {
		if got := ansi.StringWidth(line); got != 12 {
			t.Errorf("row width = %d, want 12 (10 + gutter): %q", got, line)
		}
	}
}

func TestTableRender_HasNoSelection(t *testing.T) {
	static := table.New(tokens.DefaultTheme(), sampleColumns(), sampleRows()).Render()
	if marked := markedLines(static); marked != nil {
		t.Fatalf("static table has marked lines: %q", marked)
	}
	lines := strings.Split(static, "\n")
	first := strings.NewReplacer("1 ", "", "api-gateway", "", "healthy", "", " ", "").Replace(lines[2])
	second := strings.NewReplacer("2 ", "", "auth-worker", "", "degraded", "", " ", "").Replace(lines[3])
	if first != second {
		t.Fatalf("first row is styled differently from the second:\n%q\n%q", first, second)
	}
}

// embedded is a parent program that finishes only when told to by its child.
type embedded struct {
	child table.Model
	got   tea.Msg
}

func (e embedded) Init() tea.Cmd { return e.child.Init() }

func (e embedded) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg.(type) {
	case table.DoneMsg, table.CancelledMsg:
		e.got = msg
		return e, tea.Quit
	}
	updated, cmd := e.child.Update(msg)
	e.child = updated.(table.Model)
	return e, cmd
}

func (e embedded) View() tea.View { return e.child.View() }

func TestModel_EmbeddedReportsToParent(t *testing.T) {
	for input, want := range map[string]tea.Msg{
		"\r":   table.DoneMsg{Index: 0, Row: sampleRows()[0]},
		"\x03": table.CancelledMsg{},
	} {
		parent := embedded{child: table.NewModel(tokens.MonochromeTheme(), sampleColumns(), sampleRows())}
		final, _, err := testutil.RunModel(t.Context(), parent, input)
		if err != nil {
			t.Fatalf("input %q: %v", input, err)
		}
		if got := final.(embedded).got; !reflect.DeepEqual(got, want) {
			t.Errorf("input %q: parent received %#v, want %#v", input, got, want)
		}
	}
}

func TestRun_SelectionAndNavigation(t *testing.T) {
	rows := sampleRows()

	t.Run("Immediate Enter selects first row", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), rows)
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !slices.Equal(got, rows[0]) {
			t.Fatalf("got %v, want %v", got, rows[0])
		}
	})

	t.Run("Arrow navigation", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte("\x1b[B\r"))

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), rows)
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !slices.Equal(got, rows[1]) {
			t.Fatalf("got %v, want %v", got, rows[1])
		}
	})

	t.Run("Vim navigation and bounds", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte("Gk\r"))

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), rows)
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !slices.Equal(got, rows[2]) {
			t.Fatalf("got %v, want %v", got, rows[2])
		}
	})

	t.Run("Top clamp", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte("\x1b[A\r"))

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), rows)
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if err != nil {
			t.Fatalf("Run returned error: %v", err)
		}
		if !slices.Equal(got, rows[0]) {
			t.Fatalf("got %v, want %v", got, rows[0])
		}
	})
}

func TestRun_CancellationAndErrors(t *testing.T) {
	t.Run("Ctrl+C returns ErrCancelled", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{3})

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if !errors.Is(err, table.ErrCancelled) {
			t.Fatalf("Expected ErrCancelled, got %v", err)
		}
		if got != nil {
			t.Fatalf("Expected nil row on cancel, got %v", got)
		}
	})

	t.Run("Esc returns ErrCancelled", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{27})

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
		configureTestTable(t, tbl, harness)

		got, err := tbl.Run()
		if !errors.Is(err, table.ErrCancelled) {
			t.Fatalf("Expected ErrCancelled, got %v", err)
		}
		if got != nil {
			t.Fatalf("Expected nil row on esc, got %v", got)
		}
	})

	t.Run("ErrNoRows", func(t *testing.T) {
		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), nil)
		if _, err := tbl.Run(); !errors.Is(err, table.ErrNoRows) {
			t.Fatalf("Expected ErrNoRows, got %v", err)
		}
	})

	t.Run("ErrNotTerminal with zero output", func(t *testing.T) {
		r, w, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = r.Close() }()
		defer func() { _ = w.Close() }()

		harness := testutil.NewTUIHarness()
		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
		tbl.SetInput(r)
		tbl.SetOutput(harness.Out)

		if _, err := tbl.Run(); !errors.Is(err, table.ErrNotTerminal) {
			t.Fatalf("Expected ErrNotTerminal, got %v", err)
		}
		if harness.Output() != "" {
			t.Fatalf("Expected no output on non-terminal error, got %q", harness.Output())
		}
	})

	t.Run("ReadError", func(t *testing.T) {
		errReader := &testutil.ErroredReader{Err: fmt.Errorf("read error")}
		harness := testutil.NewTUIHarness()

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
		tbl.SetInput(errReader)
		tbl.SetOutput(harness.Out)
		tbl.SetProgramOptions(
			tea.WithContext(newTestContext(t)),
			tea.WithWindowSize(80, 24),
			tea.WithoutSignals(),
		)

		if _, err := tbl.Run(); err == nil {
			t.Fatal("Expected error on read failure, got nil")
		}
	})
}

func TestRun_NOColorOverrideAndMonochrome(t *testing.T) {
	t.Setenv("NO_COLOR", "1")

	t.Run("MonochromeTheme strips ANSI color", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
		configureTestTable(t, tbl, harness)

		if _, err := tbl.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected no foreground color ANSI sequences in monochrome output, got %q", harness.Output())
		}
	})

	t.Run("Explicit color theme overrides NO_COLOR", func(t *testing.T) {
		harness := testutil.NewTUIHarness()
		harness.WriteInput([]byte{'\r'})

		tbl := table.New(tokens.DefaultTheme(), sampleColumns(), sampleRows())
		configureTestTable(t, tbl, harness)

		if _, err := tbl.Run(); err != nil {
			t.Fatalf("Run failed: %v", err)
		}
		if !strings.Contains(harness.Output(), "\x1b[38;") {
			t.Fatalf("expected TrueColor ANSI foreground sequences when theme.IsColor=true despite NO_COLOR=1, got %q", harness.Output())
		}
	})
}

func TestRun_CursorRestoredOnExit(t *testing.T) {
	harness := testutil.NewTUIHarness()
	harness.WriteInput([]byte{'\r'})

	tbl := table.New(tokens.MonochromeTheme(), sampleColumns(), sampleRows())
	configureTestTable(t, tbl, harness)

	if _, err := tbl.Run(); err != nil {
		t.Fatal(err)
	}
	out := harness.Output()
	if !strings.Contains(out, "cache-node") {
		t.Fatalf("expected last row in output, got %q", out)
	}
	if !strings.Contains(out, "\x1b[?25h") {
		t.Fatalf("expected cursor to be restored on exit, got %q", out)
	}
}

// ExampleNew demonstrates creating and rendering a static table.
func ExampleNew() {
	cols := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Name", Width: 10},
	}
	rows := []table.Row{
		{"1", "Alpha"},
		{"2", "Beta"},
	}

	tbl := table.New(tokens.MonochromeTheme(), cols, rows)
	out := tbl.Render()
	if strings.Contains(out, "Alpha") && strings.Contains(out, "Beta") {
		fmt.Println("Table rendered successfully")
	}
	// Output: Table rendered successfully
}
