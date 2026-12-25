package badge

import "github.com/riggd/bricks-ds/pkg/tokens"

// Theme returns the badge model's configured theme for testing.
func (m Model) Theme() tokens.Theme {
	return m.theme
}

// Padding returns the badge model's horizontal padding for testing.
func (m Model) Padding() int {
	return m.padding
}

// SemanticColor exposes semanticColor for unit testing variant-to-token mapping.
func SemanticColor(theme tokens.Theme, variant Variant) string {
	return semanticColor(theme, variant)
}
