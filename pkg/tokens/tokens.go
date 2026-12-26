package tokens

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// Mode selects the color variant resolved from AdaptiveColor values.
type Mode string

const (
	ModeDark  Mode = "dark"
	ModeLight Mode = "light"
)

// AdaptiveColor pairs light and dark terminal hex values for a single token.
type AdaptiveColor struct {
	Light string
	Dark  string
}

// Resolve returns the hex color for the given mode (defaulting to Dark).
func (c AdaptiveColor) Resolve(mode Mode) string {
	if mode == ModeLight {
		return c.Light
	}
	return c.Dark
}

// Theme defines the resolved color palette for the TUI.
type Theme struct {
	Primary   string
	Secondary string
	Accent    string
	Text      string
	Success   string
	Warning   string
	Error     string
	Mode      Mode
	IsColor   bool
}

// Standard adaptive colors. They have a contrast of at least 4.5:1 (WCAG AA) on
// common backgrounds: dark ones up to #282C34 and light ones down to #EFF1F5.
var (
	ColorPrimary   = AdaptiveColor{Dark: "#AC77FF", Light: "#007799"}
	ColorSecondary = AdaptiveColor{Dark: "#8B949E", Light: "#5F5F5F"}
	ColorAccent    = AdaptiveColor{Dark: "#00ADD8", Light: "#4D00BF"}
	ColorText      = AdaptiveColor{Dark: "#FFFFFF", Light: "#1F2328"}
	ColorSuccess   = AdaptiveColor{Dark: "#98C379", Light: "#2E7D32"}
	ColorWarning   = AdaptiveColor{Dark: "#E5C07B", Light: "#946300"}
	ColorError     = AdaptiveColor{Dark: "#E1717A", Light: "#CF222E"}
)

// ThemeForMode resolves the standard adaptive palette for the given mode.
func ThemeForMode(mode Mode) Theme {
	if mode != ModeLight {
		mode = ModeDark
	}
	return Theme{
		Primary:   ColorPrimary.Resolve(mode),
		Secondary: ColorSecondary.Resolve(mode),
		Accent:    ColorAccent.Resolve(mode),
		Text:      ColorText.Resolve(mode),
		Success:   ColorSuccess.Resolve(mode),
		Warning:   ColorWarning.Resolve(mode),
		Error:     ColorError.Resolve(mode),
		Mode:      mode,
		IsColor:   true,
	}
}

// DefaultTheme returns the standard dark-mode colored theme.
func DefaultTheme() Theme {
	return ThemeForMode(ModeDark)
}

// MonochromeTheme returns a no-color theme.
func MonochromeTheme() Theme {
	return Theme{
		Primary:   "",
		Secondary: "",
		Accent:    "",
		Text:      "",
		Success:   "",
		Warning:   "",
		Error:     "",
		IsColor:   false,
	}
}

// LoadForMode returns MonochromeTheme if noColor is true or NO_COLOR is set
// to a non-empty value (https://no-color.org). Otherwise it resolves mode
// (using DetectMode when mode is ModeAuto or empty) and returns the matching
// adaptive palette.
func LoadForMode(noColor bool, mode Mode) Theme {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return MonochromeTheme()
	}
	return ThemeForMode(ResolveMode(mode))
}

// Load returns MonochromeTheme if noColor is true or the NO_COLOR environment
// variable is set to a non-empty value (https://no-color.org). Otherwise it
// auto-detects the terminal mode (defaulting to ModeDark). To force color
// regardless of NO_COLOR, call DefaultTheme or ThemeForMode directly.
//
// It only reads environment variables, which few terminals set. Use
// LoadFromTerminal to also ask the terminal.
func Load(noColor bool) Theme {
	return LoadForMode(noColor, ModeAuto)
}

// LoadFromTerminal is like Load, but detects the terminal mode with QueryMode.
// Call it once at startup, before starting a Bubble Tea program or reading from
// stdin. The terminal is not queried when color is off.
func LoadFromTerminal(noColor bool) Theme {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return MonochromeTheme()
	}
	return ThemeForMode(QueryMode())
}

// hexToRGB converts a "#RRGGBB" or "#RGB" string to r, g, b components. It
// reports false if the string has another format.
func hexToRGB(hex string) (r, g, b uint8, ok bool) {
	digits, ok := strings.CutPrefix(hex, "#")
	if !ok {
		return 0, 0, 0, false
	}
	if len(digits) == 3 {
		digits = string([]byte{digits[0], digits[0], digits[1], digits[1], digits[2], digits[2]})
	}
	if len(digits) != 6 {
		return 0, 0, 0, false
	}
	rgb, err := strconv.ParseUint(digits, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return uint8(rgb >> 16), uint8(rgb >> 8), uint8(rgb), true
}

// Colorize wraps the text in ANSI TrueColor escape codes matching the hex color
// ("#RRGGBB" or "#RGB"). If the color is empty (monochrome) or invalid, it
// returns the text as-is.
//
// The result does not depend on where it is printed. Print it with
// output.Manager.PrintUI to use only the colors that the terminal supports.
func (t Theme) Colorize(text, hexColor string) string {
	if !t.IsColor {
		return text
	}
	r, g, b, ok := hexToRGB(hexColor)
	if !ok {
		return text
	}
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}
