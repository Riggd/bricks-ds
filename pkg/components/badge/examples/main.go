package main

import (
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/badge"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.LoadFromTerminal(false)
	mgr := output.NewManager()

	variants := []struct {
		label   string
		variant badge.Variant
		prefix  string
	}{
		{"DEFAULT", badge.VariantDefault, "•"},
		{"PRIMARY", badge.VariantPrimary, "★"},
		{"ACCENT", badge.VariantAccent, "◆"},
		{"SUCCESS", badge.VariantSuccess, "✓"},
		{"WARNING", badge.VariantWarning, "!"},
		{"ERROR", badge.VariantError, "✗"},
	}

	fmt.Fprintln(os.Stderr, "Badge Showcase")
	fmt.Fprintln(os.Stderr, "--------------")

	for _, v := range variants {
		b := badge.New(theme, v.label, v.variant)
		prefixed := badge.New(theme, v.label, v.variant, badge.WithPrefix(v.prefix))
		compact := badge.New(theme, v.label, v.variant, badge.WithCompact())
		mgr.PrintUI(fmt.Sprintf("%s  %s  %s", b.Render(), prefixed.Render(), compact.Render()))
	}
}
