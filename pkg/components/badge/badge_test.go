package badge_test

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/riggd/bricks-ds/internal/testutil"
	"github.com/riggd/bricks-ds/pkg/components/badge"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestNew_VariantsDarkAndLightThemes(t *testing.T) {
	themes := []struct {
		name  string
		theme tokens.Theme
	}{
		{"dark", tokens.ThemeForMode(tokens.ModeDark)},
		{"light", tokens.ThemeForMode(tokens.ModeLight)},
	}

	variants := []struct {
		name    string
		variant badge.Variant
		label   string
		colorOf func(tokens.Theme) string
	}{
		{"default", badge.VariantDefault, "DEFAULT", func(th tokens.Theme) string { return th.Secondary }},
		{"primary", badge.VariantPrimary, "PRIMARY", func(th tokens.Theme) string { return th.Primary }},
		{"accent", badge.VariantAccent, "ACCENT", func(th tokens.Theme) string { return th.Accent }},
		{"success", badge.VariantSuccess, "READY", func(th tokens.Theme) string { return th.Success }},
		{"warning", badge.VariantWarning, "WARN", func(th tokens.Theme) string { return th.Warning }},
		{"error", badge.VariantError, "FAILED", func(th tokens.Theme) string { return th.Error }},
	}

	for _, tm := range themes {
		for _, tc := range variants {
			t.Run(tm.name+"/"+tc.name, func(t *testing.T) {
				b := badge.New(tm.theme, tc.label, tc.variant)
				if b.Label() != tc.label {
					t.Fatalf("Label() = %q, want %q", b.Label(), tc.label)
				}
				if b.Variant() != tc.variant {
					t.Fatalf("Variant() = %q, want %q", b.Variant(), tc.variant)
				}
				if gotColor := badge.SemanticColor(tm.theme, tc.variant); gotColor != tc.colorOf(tm.theme) {
					t.Fatalf("SemanticColor(%q) = %q, want %q", tc.variant, gotColor, tc.colorOf(tm.theme))
				}

				rendered := b.Render()
				if !strings.Contains(rendered, "["+tc.label+"]") {
					t.Fatalf("Render() = %q, expected to contain %q", rendered, "["+tc.label+"]")
				}
				if !strings.Contains(rendered, "\x1b[") {
					t.Fatalf("expected ANSI styling in colored mode %s, got %q", tm.name, rendered)
				}
				if view := b.Model().View().Content; view != rendered {
					t.Fatalf("Model().View().Content = %q, want %q", view, rendered)
				}
			})
		}
	}
}

func TestSemanticColor_Fallbacks(t *testing.T) {
	th := tokens.Theme{
		Text:    "#FFFFFF",
		IsColor: true,
	}
	if got := badge.SemanticColor(th, badge.VariantDefault); got != "#FFFFFF" {
		t.Fatalf("SemanticColor fallback = %q, want %q", got, "#FFFFFF")
	}
	if got := badge.SemanticColor(th, badge.Variant("unknown")); got != "#FFFFFF" {
		t.Fatalf("SemanticColor unknown fallback = %q, want %q", got, "#FFFFFF")
	}

	m := badge.NewModel(tokens.DefaultTheme(), "IDLE", "")
	if m.Variant() != badge.VariantDefault {
		t.Fatalf("empty variant normalized to %q, want %q", m.Variant(), badge.VariantDefault)
	}
}

func TestBadge_MonochromeNoANSI(t *testing.T) {
	mono := tokens.MonochromeTheme()
	variants := []badge.Variant{
		badge.VariantDefault,
		badge.VariantPrimary,
		badge.VariantAccent,
		badge.VariantSuccess,
		badge.VariantWarning,
		badge.VariantError,
	}

	for _, v := range variants {
		t.Run(string(v), func(t *testing.T) {
			b := badge.New(mono, "STATUS", v)
			rendered := b.Render()
			testutil.AssertNoANSI(t, rendered)
			if rendered != " [STATUS] " {
				t.Fatalf("Render() = %q, want %q", rendered, " [STATUS] ")
			}

			view := b.Model().View()
			testutil.AssertNoANSI(t, view.Content)
			if view.Content != rendered {
				t.Fatalf("View().Content = %q, want %q", view.Content, rendered)
			}
		})
	}
}

func TestBadge_OptionsAndEmpty(t *testing.T) {
	mono := tokens.MonochromeTheme()

	t.Run("WithPrefix", func(t *testing.T) {
		b := badge.New(mono, "PASS", badge.VariantSuccess, badge.WithPrefix("✓"))
		if b.Model().Prefix() != "✓" {
			t.Fatalf("Prefix() = %q, want %q", b.Model().Prefix(), "✓")
		}
		if got := b.Render(); got != " [✓ PASS] " {
			t.Fatalf("Render() = %q, want %q", got, " [✓ PASS] ")
		}
		testutil.AssertNoANSI(t, b.Render())

		bSpace := badge.New(mono, "PASS", badge.VariantSuccess, badge.WithPrefix("✓ "))
		if got := bSpace.Render(); got != " [✓ PASS] " {
			t.Fatalf("Render() with trailing space prefix = %q, want %q", got, " [✓ PASS] ")
		}

		bPrefixOnly := badge.New(mono, "", badge.VariantAccent, badge.WithPrefix("●"))
		if got := bPrefixOnly.Render(); got != " [●] " {
			t.Fatalf("Render() prefix only = %q, want %q", got, " [●] ")
		}
	})

	t.Run("WithCompact", func(t *testing.T) {
		b := badge.New(mono, "COMPACT", badge.VariantPrimary, badge.WithCompact())
		if !b.Model().Compact() {
			t.Fatal("expected Compact() == true")
		}
		if b.Model().Padding() != 0 {
			t.Fatalf("Padding() = %d, want 0", b.Model().Padding())
		}
		if got := b.Render(); got != "[COMPACT]" {
			t.Fatalf("Render() = %q, want %q", got, "[COMPACT]")
		}
		testutil.AssertNoANSI(t, gotOrEmpty(b))
	})

	t.Run("WithPadding", func(t *testing.T) {
		b := badge.New(mono, "PAD", badge.VariantAccent, badge.WithPadding(2))
		if b.Model().Padding() != 2 {
			t.Fatalf("Padding() = %d, want 2", b.Model().Padding())
		}
		if got := b.Render(); got != "  [PAD]  " {
			t.Fatalf("Render() = %q, want %q", got, "  [PAD]  ")
		}

		bNeg := badge.New(mono, "NEG", badge.VariantAccent, badge.WithPadding(-3))
		if bNeg.Model().Padding() != 0 {
			t.Fatalf("negative Padding() = %d, want 0", bNeg.Model().Padding())
		}
		if got := bNeg.Render(); got != "[NEG]" {
			t.Fatalf("Render() = %q, want %q", got, "[NEG]")
		}
	})

	t.Run("Empty", func(t *testing.T) {
		b := badge.New(mono, "", badge.VariantDefault)
		if got := b.Render(); got != "" {
			t.Fatalf("Render() for empty badge = %q, want empty string", got)
		}
	})
}

func gotOrEmpty(b *badge.Badge) string {
	return b.Render()
}

func TestBadge_SetLabelAndSetVariant(t *testing.T) {
	theme := tokens.DefaultTheme()
	b := badge.New(theme, "PENDING", badge.VariantWarning)

	initial := b.Render()
	if !strings.Contains(initial, "[PENDING]") {
		t.Fatalf("initial Render() = %q, expected [PENDING]", initial)
	}

	b.SetLabel("HEALTHY")
	b.SetVariant(badge.VariantSuccess)

	if b.Label() != "HEALTHY" {
		t.Fatalf("Label() = %q, want %q", b.Label(), "HEALTHY")
	}
	if b.Variant() != badge.VariantSuccess {
		t.Fatalf("Variant() = %q, want %q", b.Variant(), badge.VariantSuccess)
	}

	updated := b.Render()
	if !strings.Contains(updated, "[HEALTHY]") {
		t.Fatalf("updated Render() = %q, expected [HEALTHY]", updated)
	}
	if updated == initial {
		t.Fatalf("expected updated Render() to differ from initial %q", initial)
	}

	b.SetVariant("")
	if b.Variant() != badge.VariantDefault {
		t.Fatalf("empty SetVariant() = %q, want %q", b.Variant(), badge.VariantDefault)
	}
}

func TestModel_TeaModelInitUpdateView(t *testing.T) {
	m := badge.NewModel(tokens.MonochromeTheme(), "SYNCED", badge.VariantSuccess, badge.WithCompact())

	var _ tea.Model = m

	if cmd := m.Init(); cmd != nil {
		t.Fatalf("Init() returned non-nil cmd: %v", cmd)
	}

	updated, cmd := m.Update(testutil.KeyPress('x'))
	if cmd != nil {
		t.Fatalf("Update() returned non-nil cmd: %v", cmd)
	}
	m2, ok := updated.(badge.Model)
	if !ok {
		t.Fatalf("Update() returned %T, want badge.Model", updated)
	}
	if m2.View().Content != "[SYNCED]" {
		t.Fatalf("View().Content = %q, want %q", m2.View().Content, "[SYNCED]")
	}
}

type compositeParentModel struct {
	status badge.Model
	quit   bool
}

func (p compositeParentModel) Init() tea.Cmd {
	return p.status.Init()
}

func (p compositeParentModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	updated, cmd := p.status.Update(msg)
	p.status = updated.(badge.Model)

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "s":
			p.status.SetLabel("DONE")
			p.status.SetVariant(badge.VariantSuccess)
		case "q":
			p.quit = true
			return p, tea.Quit
		}
	}
	return p, cmd
}

func (p compositeParentModel) View() tea.View {
	return tea.NewView("Deploy: " + p.status.View().Content)
}

func TestModel_ProgramHarnessComposition(t *testing.T) {
	parent := compositeParentModel{
		status: badge.NewModel(tokens.MonochromeTheme(), "RUNNING", badge.VariantAccent, badge.WithCompact()),
	}

	finalModel, out, err := testutil.RunModel(t.Context(), parent, "sq")
	if err != nil {
		t.Fatalf("RunModel() failed: %v", err)
	}

	fm, ok := finalModel.(compositeParentModel)
	if !ok {
		t.Fatalf("final model = %T, want compositeParentModel", finalModel)
	}
	if !fm.quit {
		t.Fatal("expected parent model to record quit")
	}
	if fm.status.Label() != "DONE" || fm.status.Variant() != badge.VariantSuccess {
		t.Fatalf("unexpected final badge state: label=%q variant=%q", fm.status.Label(), fm.status.Variant())
	}

	testutil.AssertNoANSI(t, fm.View().Content)
	testutil.AssertNoANSI(t, fm.status.View().Content)
	if !strings.Contains(out, "Deploy: [DONE]") {
		t.Fatalf("expected composed output to contain %q, got %q", "Deploy: [DONE]", out)
	}
}

// ExampleNew demonstrates creating and rendering a status badge.
func ExampleNew() {
	b := badge.New(tokens.MonochromeTheme(), "READY", badge.VariantSuccess, badge.WithCompact())
	fmt.Println(b.Render())
	// Output: [READY]
}
