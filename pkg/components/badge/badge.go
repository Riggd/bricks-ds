package badge

import (
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// Variant defines the semantic visual style of a status badge.
type Variant string

const (
	// VariantDefault renders a neutral status badge using the secondary/text token.
	VariantDefault Variant = "default"
	// VariantPrimary renders a primary-themed badge.
	VariantPrimary Variant = "primary"
	// VariantAccent renders an accent-themed badge.
	VariantAccent Variant = "accent"
	// VariantSuccess renders a success status badge.
	VariantSuccess Variant = "success"
	// VariantWarning renders a warning status badge.
	VariantWarning Variant = "warning"
	// VariantError renders an error status badge.
	VariantError Variant = "error"
)

// Option configures a Badge or Model at construction time.
type Option func(*Model)

// WithPrefix sets an optional tag or icon prefix displayed before the badge label.
func WithPrefix(prefix string) Option {
	return func(m *Model) {
		m.prefix = prefix
	}
}

// WithCompact disables outer horizontal padding around the rendered badge.
func WithCompact() Option {
	return func(m *Model) {
		m.padding = 0
	}
}

// WithPadding configures the horizontal padding (in spaces on each side) around
// the rendered badge. Negative values are clamped to 0.
func WithPadding(horizontal int) Option {
	return func(m *Model) {
		if horizontal < 0 {
			horizontal = 0
		}
		m.padding = horizontal
	}
}

// Model is an embeddable Bubble Tea v2 status badge model implementing tea.Model.
type Model struct {
	theme   tokens.Theme
	label   string
	variant Variant
	prefix  string
	padding int
}

// NewModel creates an embeddable Bubble Tea v2 status badge model.
func NewModel(theme tokens.Theme, label string, variant Variant, opts ...Option) Model {
	m := Model{
		theme:   theme,
		label:   label,
		variant: normalizeVariant(variant),
		padding: 1,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&m)
		}
	}
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	return m, nil
}

// View implements tea.Model.
func (m Model) View() tea.View {
	return tea.NewView(m.Render())
}

// Render returns the formatted and theme-styled badge string.
func (m Model) Render() string {
	text := m.formatText()
	if text == "" {
		return ""
	}

	s := lipgloss.NewStyle()
	if m.padding > 0 {
		s = s.Padding(0, m.padding)
	}
	if m.theme.IsColor {
		if hex := semanticColor(m.theme, m.variant); hex != "" {
			s = s.Foreground(lipgloss.Color(hex))
		}
		s = s.Bold(true)
	}
	return s.Render(text)
}

// SetLabel updates the badge label text.
func (m *Model) SetLabel(label string) {
	m.label = label
}

// SetVariant updates the badge semantic variant.
func (m *Model) SetVariant(variant Variant) {
	m.variant = normalizeVariant(variant)
}

// Label returns the current badge label.
func (m Model) Label() string {
	return m.label
}

// Variant returns the current badge variant.
func (m Model) Variant() Variant {
	return m.variant
}

// Prefix returns the configured prefix string.
func (m Model) Prefix() string {
	return m.prefix
}

// Compact reports whether outer horizontal padding is disabled.
func (m Model) Compact() bool {
	return m.padding == 0
}

func (m Model) formatText() string {
	var inner string
	switch {
	case m.prefix != "" && m.label != "":
		if strings.HasSuffix(m.prefix, " ") {
			inner = m.prefix + m.label
		} else {
			inner = m.prefix + " " + m.label
		}
	case m.prefix != "":
		inner = m.prefix
	case m.label != "":
		inner = m.label
	default:
		return ""
	}
	return "[" + inner + "]"
}

// Badge is a standalone status badge component backed by a Bubble Tea v2 Model.
type Badge struct {
	model Model
}

// New creates a new standalone status badge component.
func New(theme tokens.Theme, label string, variant Variant, opts ...Option) *Badge {
	return &Badge{
		model: NewModel(theme, label, variant, opts...),
	}
}

// Render returns the rendered badge string.
func (b *Badge) Render() string {
	return b.model.Render()
}

// SetLabel updates the badge label text.
func (b *Badge) SetLabel(label string) {
	b.model.SetLabel(label)
}

// SetVariant updates the badge semantic variant.
func (b *Badge) SetVariant(variant Variant) {
	b.model.SetVariant(variant)
}

// Label returns the current badge label.
func (b *Badge) Label() string {
	return b.model.Label()
}

// Variant returns the current badge variant.
func (b *Badge) Variant() Variant {
	return b.model.Variant()
}

// Model returns a copy of the underlying Bubble Tea v2 Model.
func (b *Badge) Model() Model {
	return b.model
}

func normalizeVariant(variant Variant) Variant {
	if variant == "" {
		return VariantDefault
	}
	return variant
}

func semanticColor(theme tokens.Theme, variant Variant) string {
	switch variant {
	case VariantPrimary:
		return theme.Primary
	case VariantAccent:
		return theme.Accent
	case VariantSuccess:
		return theme.Success
	case VariantWarning:
		return theme.Warning
	case VariantError:
		return theme.Error
	default:
		if theme.Secondary != "" {
			return theme.Secondary
		}
		return theme.Text
	}
}
