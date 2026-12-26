package table

import (
	"errors"
	"io"
	"os"
	"slices"
	"strings"

	bubblestable "charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/colorprofile"
	"github.com/charmbracelet/x/ansi"
	"github.com/riggd/bricks-ds/pkg/tokens"
	"golang.org/x/term"
)

const (
	defaultMaxVisibleRows = 20

	// selectedMarker and emptyMarker fill the gutter to the left of a Model's
	// rows. They must have the same display width.
	selectedMarker = "> "
	emptyMarker    = "  "
)

var (
	// ErrNoRows is returned by Run when the table has no rows to select from.
	ErrNoRows = errors.New("no rows to select from")
	// ErrNotTerminal is returned by Run when input is not an interactive
	// terminal, for example when stdin is piped.
	ErrNotTerminal = errors.New("input is not a terminal")
	// ErrCancelled is returned by Run when the user cancels selection (for example, Ctrl+C or Esc).
	ErrCancelled = errors.New("cancelled")
)

// Column defines a table column's header title and display width.
type Column = bubblestable.Column

// Row represents a single row of cell values in the table.
type Row = bubblestable.Row

// Option configures a table Model or Table.
type Option func(*config)

type config struct {
	height     int
	hasHeight  bool
	width      int
	hasWidth   bool
	focused    bool
	hasFocused bool
}

// WithHeight sets the total rendered height of the table (including headers).
// The table is shortened if this exceeds the terminal height.
func WithHeight(h int) Option {
	return func(c *config) {
		c.height = h
		c.hasHeight = true
	}
}

// WithWidth sets the viewport width of the table, excluding the two-column
// selection gutter that Model and Run draw to its left.
func WithWidth(w int) Option {
	return func(c *config) {
		c.width = w
		c.hasWidth = true
	}
}

// WithFocused sets whether the table is focused for keyboard navigation.
func WithFocused(focused bool) Option {
	return func(c *config) {
		c.focused = focused
		c.hasFocused = true
	}
}

// DoneMsg is sent by Model when the user confirms a row selection.
type DoneMsg struct {
	Index int // zero-based index of the selected row
	Row   Row // copy of the selected row
}

// CancelledMsg is sent by Model when the user cancels selection (for example, Ctrl+C or Esc).
type CancelledMsg struct{}

// Model is an embeddable Bubble Tea v2 table model implementing tea.Model.
//
// Rows scroll to fit the height of the last tea.WindowSizeMsg passed to Update.
// A parent that gives the table only part of the screen should forward a
// message with that part's height.
//
// Model sends DoneMsg or CancelledMsg once the user finishes, and then ignores
// further input. It never quits the program; that is up to the parent.
type Model struct {
	theme        tokens.Theme
	table        bubblestable.Model
	height       int // height set by WithHeight, if hasHeight
	hasHeight    bool
	maxHeight    int // available lines, or 0 if unknown
	headerHeight int
	width        int
	done         bool
	cancelled    bool
}

// NewModel creates an embeddable Bubble Tea v2 table model.
func NewModel(theme tokens.Theme, cols []Column, rows []Row, opts ...Option) Model {
	cfg := config{
		focused: true,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	clonedCols := slices.Clone(cols)
	clonedRows := cloneRows(rows)
	styles := stylesForTheme(theme)
	hdrHeight := headerHeight(clonedCols, styles)

	width := cfg.width
	if !cfg.hasWidth {
		width = naturalTableWidth(clonedCols, styles)
	}

	tableOpts := []bubblestable.Option{
		bubblestable.WithColumns(clonedCols),
		bubblestable.WithRows(clonedRows),
		bubblestable.WithStyles(styles),
	}

	m := Model{
		theme:        theme,
		table:        bubblestable.New(tableOpts...),
		height:       max(0, cfg.height),
		hasHeight:    cfg.hasHeight,
		headerHeight: hdrHeight,
		width:        max(0, width),
	}
	m.updateHeight()
	m.setFocused(cfg.focused)
	return m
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
		m.maxHeight = msg.Height
		m.updateHeight()
		return m, nil

	case tea.InterruptMsg:
		m.cancelled = true
		return m, send(CancelledMsg{})

	case tea.KeyPressMsg:
		switch msg.String() {
		case "ctrl+c":
			m.cancelled = true
			return m, send(CancelledMsg{})
		case "esc":
			if m.table.Focused() {
				m.cancelled = true
				return m, send(CancelledMsg{})
			}
			return m, nil
		case "enter":
			if m.table.Focused() && len(m.table.Rows()) > 0 {
				m.done = true
				return m, send(DoneMsg{Index: m.table.Cursor(), Row: m.SelectedRow()})
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

// View implements tea.Model.
func (m Model) View() tea.View {
	return tea.NewView(m.Render())
}

// Render returns the rendered table string without a trailing newline.
// Rows are preceded by a two-column gutter that marks the selected row while
// the table is focused and stays blank otherwise, so that changing focus does
// not shift the layout.
func (m Model) Render() string {
	content := m.renderTable()
	if content == "" {
		return ""
	}

	lines := strings.Split(content, "\n")
	for i, line := range lines {
		if m.table.Focused() && i >= m.headerHeight {
			if strings.HasPrefix(ansi.Strip(line), selectedMarker) {
				continue
			}
			// The viewport is widened to fit the marker, so trim other rows back.
			line = ansi.Truncate(line, m.width, "")
		}
		lines[i] = emptyMarker + line
	}
	return strings.Join(lines, "\n")
}

func (m Model) renderTable() string {
	return strings.TrimRight(m.table.View(), "\n")
}

// SelectedRow returns a copy of the currently selected row, or nil if cancelled or empty.
func (m Model) SelectedRow() Row {
	if m.cancelled {
		return nil
	}
	row := m.table.SelectedRow()
	if row == nil {
		return nil
	}
	return slices.Clone(row)
}

// Cursor returns the zero-based index of the currently selected row.
func (m Model) Cursor() int {
	return m.table.Cursor()
}

// Done reports whether the user confirmed a row selection with Enter.
func (m Model) Done() bool {
	return m.done
}

// Cancelled reports whether selection was cancelled.
func (m Model) Cancelled() bool {
	return m.cancelled
}

// SetRows replaces the table's rows and updates the viewport height if no explicit
// height option was configured.
func (m *Model) SetRows(rows []Row) {
	m.table.SetRows(cloneRows(rows))
	m.updateHeight()
}

// updateHeight fits the table to its rows (or the configured height) and to the
// available lines, keeping the selected row visible.
func (m *Model) updateHeight() {
	rows := len(m.table.Rows())
	height := m.height
	if !m.hasHeight {
		height = 0
		if rows > 0 {
			height = m.headerHeight + min(rows, defaultMaxVisibleRows)
		}
	}
	if m.maxHeight > 0 {
		height = min(height, max(m.maxHeight, m.headerHeight+1))
	}
	m.table.SetHeight(height)
	if rows > 0 {
		m.table.SetCursor(m.table.Cursor())
	}
}

// Rows returns a defensive copy of the table rows.
func (m Model) Rows() []Row {
	return cloneRows(m.table.Rows())
}

// Columns returns a defensive copy of the table columns.
func (m Model) Columns() []Column {
	return slices.Clone(m.table.Columns())
}

// Focus enables interactive navigation and selection on the table.
func (m *Model) Focus() {
	m.setFocused(true)
}

// Blur disables interactive navigation and selection on the table.
func (m *Model) Blur() {
	m.setFocused(false)
}

// setFocused updates focus along with the selected-row style and viewport
// width, which only account for the selection marker while focused.
func (m *Model) setFocused(focused bool) {
	styles := stylesForTheme(m.theme)
	width := m.width
	if focused {
		styles.Selected = selectedStyle(m.theme)
		if width > 0 {
			width += lipgloss.Width(selectedMarker)
		}
		m.table.Focus()
	} else {
		m.table.Blur()
	}
	m.table.SetStyles(styles)
	m.table.SetWidth(width)
}

// Focused reports whether the table is currently focused.
func (m Model) Focused() bool {
	return m.table.Focused()
}

// Table supports both static table rendering and interactive row selection.
type Table struct {
	theme       tokens.Theme
	cols        []Column
	rows        []Row
	opts        []Option
	in          io.Reader
	out         io.Writer
	programOpts []tea.ProgramOption
}

// New creates a standalone table component writing interactive UI output to os.Stderr.
func New(theme tokens.Theme, cols []Column, rows []Row, opts ...Option) *Table {
	return &Table{
		theme: theme,
		cols:  slices.Clone(cols),
		rows:  cloneRows(rows),
		opts:  slices.Clone(opts),
		in:    os.Stdin,
		out:   os.Stderr,
	}
}

// Render returns a static string rendering of the table, without a selection
// gutter or highlighted row.
func (t *Table) Render() string {
	m := NewModel(t.theme, t.cols, t.rows, t.opts...)
	m.Blur()
	return m.renderTable()
}

// Run starts interactive row selection and returns the chosen row.
// It returns ErrNoRows, ErrNotTerminal, or ErrCancelled when no row can be selected.
func (t *Table) Run() (Row, error) {
	if len(t.rows) == 0 {
		return nil, ErrNoRows
	}

	if f, ok := t.in.(*os.File); ok {
		if !term.IsTerminal(int(f.Fd())) {
			return nil, ErrNotTerminal
		}
	}

	out := t.out
	if out == nil {
		out = os.Stderr
	}

	model := NewModel(t.theme, t.cols, t.rows, t.opts...)
	model.Focus()

	rm := runModel{Model: model}
	programOpts := make([]tea.ProgramOption, 0, 3+len(t.programOpts))
	programOpts = append(programOpts,
		tea.WithInput(t.in),
		tea.WithOutput(out),
		colorProfileOption(t.theme),
	)
	programOpts = append(programOpts, t.programOpts...)

	p := tea.NewProgram(rm, programOpts...)
	finalModel, err := p.Run()
	if errors.Is(err, tea.ErrInterrupted) {
		return nil, ErrCancelled
	}
	if err != nil {
		return nil, err
	}

	if finalRM, ok := finalModel.(runModel); ok {
		if finalRM.Cancelled() || !finalRM.Done() {
			return nil, ErrCancelled
		}
		return finalRM.SelectedRow(), nil
	}

	return nil, nil
}

// SetRows replaces the rows used by subsequent Render or Run calls.
func (t *Table) SetRows(rows []Row) {
	t.rows = cloneRows(rows)
}

// Rows returns a defensive copy of the table's rows.
func (t *Table) Rows() []Row {
	return cloneRows(t.rows)
}

// Columns returns a defensive copy of the table's columns.
func (t *Table) Columns() []Column {
	return slices.Clone(t.cols)
}

// runModel wraps Model for standalone Table.Run execution so the final cursor
// rests below the last rendered row rather than on it.
type runModel struct {
	Model
}

func (r runModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if size, ok := msg.(tea.WindowSizeMsg); ok && size.Height > 0 {
		// Leave room for the trailing line added by View.
		size.Height = max(1, size.Height-1)
		msg = size
	}
	updated, cmd := r.Model.Update(msg)
	r.Model = updated.(Model)
	if r.Done() || r.Cancelled() {
		return r, tea.Quit
	}
	return r, cmd
}

func (r runModel) View() tea.View {
	v := r.Model.View()
	if v.Content != "" && !strings.HasSuffix(v.Content, "\n") {
		v.Content += "\n"
	}
	return v
}

func stylesForTheme(theme tokens.Theme) bubblestable.Styles {
	header := lipgloss.NewStyle().
		Padding(0, 1).
		BorderStyle(lipgloss.NormalBorder()).
		BorderBottom(true)
	cell := lipgloss.NewStyle().Padding(0, 1)

	if theme.IsColor {
		header = header.Bold(true)
		if theme.Primary != "" {
			header = header.Foreground(lipgloss.Color(theme.Primary))
		}
		if theme.Secondary != "" {
			header = header.BorderForeground(lipgloss.Color(theme.Secondary))
		}
		if theme.Text != "" {
			cell = cell.Foreground(lipgloss.Color(theme.Text))
		}
	}

	return bubblestable.Styles{
		Header:   header,
		Cell:     cell,
		Selected: lipgloss.NewStyle(),
	}
}

// selectedStyle prefixes the row with selectedMarker and drops the styles of
// its cells, which would otherwise override the row's own color.
func selectedStyle(theme tokens.Theme) lipgloss.Style {
	s := lipgloss.NewStyle().Transform(func(row string) string {
		return selectedMarker + ansi.Strip(row)
	})
	if theme.IsColor {
		s = s.Bold(true)
		if theme.Primary != "" {
			s = s.Foreground(lipgloss.Color(theme.Primary))
		}
	}
	return s
}

func naturalTableWidth(cols []Column, styles bubblestable.Styles) int {
	frame := max(styles.Header.GetHorizontalFrameSize(), styles.Cell.GetHorizontalFrameSize())
	total := 0
	for _, col := range cols {
		if col.Width <= 0 {
			continue
		}
		total += col.Width + frame
	}
	return total
}

func headerHeight(cols []Column, styles bubblestable.Styles) int {
	for _, col := range cols {
		if col.Width > 0 {
			return lipgloss.Height(styles.Header.Render(" "))
		}
	}
	return 1
}

func cloneRows(rows []Row) []Row {
	if rows == nil {
		return nil
	}
	cloned := make([]Row, len(rows))
	for i, r := range rows {
		cloned[i] = slices.Clone(r)
	}
	return cloned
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

func send(msg tea.Msg) tea.Cmd {
	return func() tea.Msg { return msg }
}
