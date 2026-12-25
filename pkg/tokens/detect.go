package tokens

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

// ModeAuto requests automatic terminal background detection.
const ModeAuto Mode = "auto"

// ParseMode parses a mode name ("auto", "dark", or "light"), ignoring case
// and surrounding whitespace.
func ParseMode(s string) (Mode, error) {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "", string(ModeAuto):
		return ModeAuto, nil
	case string(ModeDark):
		return ModeDark, nil
	case string(ModeLight):
		return ModeLight, nil
	default:
		return "", fmt.Errorf("invalid theme mode %q (expected auto, dark, or light)", s)
	}
}

// ParseColorFGBG parses the COLORFGBG environment variable ("fg;bg" or
// "fg;extra;bg") and returns the inferred terminal mode.
// Standard ANSI background indices 0-6 and 8 are treated as dark;
// 7 and 9-15 are treated as light.
func ParseColorFGBG(value string) (Mode, bool) {
	value = strings.TrimSpace(value)
	if value == "" {
		return "", false
	}
	parts := strings.Split(value, ";")
	bg, err := strconv.Atoi(strings.TrimSpace(parts[len(parts)-1]))
	if err != nil {
		return "", false
	}
	switch {
	case (bg >= 0 && bg <= 6) || bg == 8:
		return ModeDark, true
	case bg == 7 || (bg >= 9 && bg <= 15):
		return ModeLight, true
	default:
		return "", false
	}
}

// DetectMode returns the best-guess terminal mode using COLORFGBG,
// defaulting to ModeDark when the environment does not advertise one.
func DetectMode() Mode {
	if mode, ok := ParseColorFGBG(os.Getenv("COLORFGBG")); ok {
		return mode
	}
	return ModeDark
}

// ResolveMode resolves ModeAuto (or empty) using DetectMode and leaves
// explicit ModeDark / ModeLight values intact.
func ResolveMode(mode Mode) Mode {
	if mode == ModeLight {
		return ModeLight
	}
	if mode == ModeDark {
		return ModeDark
	}
	return DetectMode()
}
