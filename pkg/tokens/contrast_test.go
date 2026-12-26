package tokens

import (
	"image/color"
	"math"
	"testing"
)

func parse(t *testing.T, hex string) color.Color {
	t.Helper()
	r, g, b, ok := hexToRGB(hex)
	if !ok {
		t.Fatalf("invalid color %q", hex)
	}
	return color.RGBA{r, g, b, 0xff}
}

func TestStandardColors_Contrast(t *testing.T) {
	colors := map[string]AdaptiveColor{
		"Primary":   ColorPrimary,
		"Secondary": ColorSecondary,
		"Accent":    ColorAccent,
		"Text":      ColorText,
		"Success":   ColorSuccess,
		"Warning":   ColorWarning,
		"Error":     ColorError,
	}
	backgrounds := map[Mode][]string{
		ModeDark:  {"#000000", "#1E1E1E", "#282C34"},
		ModeLight: {"#FFFFFF", "#FDF6E3", "#EFF1F5"},
	}
	for name, c := range colors {
		for mode, hexes := range backgrounds {
			for _, hex := range hexes {
				fg, bg := luminance(parse(t, c.Resolve(mode))), luminance(parse(t, hex))
				ratio := (math.Max(fg, bg) + 0.05) / (math.Min(fg, bg) + 0.05)
				if ratio < 4.5 {
					t.Errorf("%s %s (%s) on %s has contrast %.2f, want at least 4.5", mode, name, c.Resolve(mode), hex, ratio)
				}
			}
		}
	}
}

func TestModeForBackground(t *testing.T) {
	tests := []struct {
		hex  string
		want Mode
	}{
		{"#000000", ModeDark},
		{"#282C34", ModeDark},
		{"#002B36", ModeDark},
		{"#FDF6E3", ModeLight},
		{"#EFF1F5", ModeLight},
		{"#FFFFFF", ModeLight},
	}
	for _, tt := range tests {
		if got := modeForBackground(parse(t, tt.hex)); got != tt.want {
			t.Errorf("modeForBackground(%s) = %q, want %q", tt.hex, got, tt.want)
		}
	}
}

func TestLoadFromTerminal(t *testing.T) {
	// Tests have no terminal on stdin, so only the environment counts.
	t.Setenv("NO_COLOR", "")
	t.Setenv("COLORFGBG", "0;15")
	if got := LoadFromTerminal(false); got.Mode != ModeLight || !got.IsColor {
		t.Errorf("LoadFromTerminal(false) = {Mode:%q, IsColor:%v}, want {light, true}", got.Mode, got.IsColor)
	}
	if got := LoadFromTerminal(true); got.IsColor {
		t.Error("LoadFromTerminal(true) has color")
	}
	t.Setenv("NO_COLOR", "1")
	if got := LoadFromTerminal(false); got.IsColor {
		t.Error("LoadFromTerminal(false) has color with NO_COLOR set")
	}
}
