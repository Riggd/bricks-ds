package tokens

import (
	"fmt"
	"os"
)

// Theme defines the color palette for the TUI
type Theme struct {
	Primary   string
	Secondary string
	Text      string
	Success   string
	Error     string
	IsColor   bool
}

// Standard colors
const (
	ColorPrimary   = "#00ADD8"
	ColorSecondary = "#5F5F5F"
	ColorText      = "#FFFFFF"
	ColorSuccess   = "#98C379"
	ColorError     = "#E06C75"
)

// DefaultTheme returns the standard colored theme
func DefaultTheme() Theme {
	return Theme{
		Primary:   ColorPrimary,
		Secondary: ColorSecondary,
		Text:      ColorText,
		Success:   ColorSuccess,
		Error:     ColorError,
		IsColor:   true,
	}
}

// MonochromeTheme returns a no-color theme
func MonochromeTheme() Theme {
	return Theme{
		Primary:   "",
		Secondary: "",
		Text:      "",
		Success:   "",
		Error:     "",
		IsColor:   false,
	}
}

// Load returns MonochromeTheme if noColor is true or the NO_COLOR environment
// variable is set to a non-empty value (https://no-color.org). Otherwise it
// returns DefaultTheme. To force color regardless of NO_COLOR, call
// DefaultTheme directly.
func Load(noColor bool) Theme {
	if noColor || os.Getenv("NO_COLOR") != "" {
		return MonochromeTheme()
	}
	return DefaultTheme()
}

// hexToRGB converts a hex string to r, g, b components
func hexToRGB(hex string) (uint8, uint8, uint8) {
	var r, g, b uint8
	if len(hex) == 7 && hex[0] == '#' {
		fmt.Sscanf(hex, "#%02x%02x%02x", &r, &g, &b)
	}
	return r, g, b
}

// Colorize wraps the text in ANSI TrueColor escape codes matching the hex color
// If color is empty (monochrome), it returns the text as-is.
func (t Theme) Colorize(text, hexColor string) string {
	if !t.IsColor || hexColor == "" {
		return text
	}
	r, g, b := hexToRGB(hexColor)
	return fmt.Sprintf("\x1b[38;2;%d;%d;%dm%s\x1b[0m", r, g, b, text)
}
