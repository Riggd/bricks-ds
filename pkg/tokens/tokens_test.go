package tokens_test

import (
	"testing"

	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestLoad(t *testing.T) {
	tests := []struct {
		name    string
		noColor bool
		env     string
		want    bool // IsColor
	}{
		{"Default", false, "", true},
		{"NoColor flag", true, "", false},
		{"NO_COLOR env", false, "1", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.env)
			got := tokens.Load(tt.noColor)
			if got.IsColor != tt.want {
				t.Errorf("Load(%v).IsColor = %v, want %v", tt.noColor, got.IsColor, tt.want)
			}
		})
	}
}

func TestAdaptiveColor_Resolve(t *testing.T) {
	c := tokens.AdaptiveColor{Light: "#111111", Dark: "#EEEEEE"}
	if got := c.Resolve(tokens.ModeLight); got != "#111111" {
		t.Errorf("Resolve(ModeLight) = %q, want %q", got, "#111111")
	}
	if got := c.Resolve(tokens.ModeDark); got != "#EEEEEE" {
		t.Errorf("Resolve(ModeDark) = %q, want %q", got, "#EEEEEE")
	}
	if got := c.Resolve(""); got != "#EEEEEE" {
		t.Errorf("Resolve(\"\") = %q, want %q", got, "#EEEEEE")
	}
}

func TestThemeForMode(t *testing.T) {
	dark := tokens.ThemeForMode(tokens.ModeDark)
	light := tokens.ThemeForMode(tokens.ModeLight)

	if dark.Mode != tokens.ModeDark || !dark.IsColor {
		t.Errorf("dark theme = {Mode:%q, IsColor:%v}, want {dark, true}", dark.Mode, dark.IsColor)
	}
	if light.Mode != tokens.ModeLight || !light.IsColor {
		t.Errorf("light theme = {Mode:%q, IsColor:%v}, want {light, true}", light.Mode, light.IsColor)
	}
	if dark.Primary != tokens.ColorPrimary.Dark {
		t.Errorf("dark.Primary = %q, want %q", dark.Primary, tokens.ColorPrimary.Dark)
	}
	if light.Primary != tokens.ColorPrimary.Light {
		t.Errorf("light.Primary = %q, want %q", light.Primary, tokens.ColorPrimary.Light)
	}
	if dark.Accent == "" || light.Accent == "" {
		t.Errorf("expected Accent token to be populated for both modes")
	}
	if dark.Warning == "" || light.Warning == "" {
		t.Errorf("expected Warning token to be populated for both modes")
	}
}

func TestLoadForMode(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	got := tokens.LoadForMode(false, tokens.ModeLight)
	if !got.IsColor || got.Mode != tokens.ModeLight {
		t.Errorf("LoadForMode(false, ModeLight) = {Mode:%q, IsColor:%v}, want {light, true}", got.Mode, got.IsColor)
	}
	t.Setenv("NO_COLOR", "1")
	got = tokens.LoadForMode(false, tokens.ModeLight)
	if got.IsColor {
		t.Errorf("LoadForMode(false, ModeLight) with NO_COLOR=1 returned IsColor=true, want false")
	}
}

func TestTheme_Colorize(t *testing.T) {
	tests := []struct {
		name     string
		theme    tokens.Theme
		text     string
		hex      string
		wantANSI bool // Simply check if it contains ANSI escape code start
	}{
		{
			name:     "Color Enabled",
			theme:    tokens.DefaultTheme(),
			text:     "Hello",
			hex:      "#FF0000",
			wantANSI: true,
		},
		{
			name:     "Color Disabled",
			theme:    tokens.MonochromeTheme(),
			text:     "Hello",
			hex:      "#FF0000",
			wantANSI: false,
		},
		{
			name:     "Empty Hex",
			theme:    tokens.DefaultTheme(),
			text:     "Hello",
			hex:      "",
			wantANSI: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.theme.Colorize(tt.text, tt.hex)
			hasANSI := len(got) > len(tt.text) && got[0] == '\x1b'
			if hasANSI != tt.wantANSI {
				t.Errorf("Colorize() hasANSI = %v, want %v (got %q)", hasANSI, tt.wantANSI, got)
			}
			if !tt.wantANSI && got != tt.text {
				t.Errorf("Colorize() = %q, want %q", got, tt.text)
			}
		})
	}
}

func TestTheme_ColorizeInvalidColor(t *testing.T) {
	theme := tokens.DefaultTheme()
	for _, hex := range []string{"", "#", "#FF", "#FFFF", "FFFFFF", "#GGGGGG", "#+12345", "#FFFFFFFF", "red"} {
		if got := theme.Colorize("Hello", hex); got != "Hello" {
			t.Errorf("Colorize(%q) = %q, want plain text", hex, got)
		}
	}
	if short, long := theme.Colorize("Hello", "#fA0"), theme.Colorize("Hello", "#FFAA00"); short != long {
		t.Errorf("Colorize with short hex = %q, want %q", short, long)
	}
}

func TestHexToRGB(t *testing.T) {
	tests := []struct {
		name    string
		hex     string
		r, g, b uint8
		ok      bool
	}{
		{"White", "#FFFFFF", 255, 255, 255, true},
		{"Black", "#000000", 0, 0, 0, true},
		{"Red", "#FF0000", 255, 0, 0, true},
		{"Green", "#00FF00", 0, 255, 0, true},
		{"Blue", "#0000FF", 0, 0, 255, true},
		{"Short", "#18f", 17, 136, 255, true},
		{"Invalid Length", "#FFFF", 0, 0, 0, false},
		{"Invalid Digit", "#GG0000", 0, 0, 0, false},
		{"No Hash", "FFFFFF", 0, 0, 0, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, g, b, ok := tokens.HexToRGB(tt.hex)
			if r != tt.r || g != tt.g || b != tt.b || ok != tt.ok {
				t.Errorf("HexToRGB(%q) = (%d, %d, %d, %v), want (%d, %d, %d, %v)", tt.hex, r, g, b, ok, tt.r, tt.g, tt.b, tt.ok)
			}
		})
	}
}
