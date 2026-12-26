package tokens

import (
	"fmt"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/riggd/bricks-ds/internal/termbg"
)

// queryTimeout limits how long QueryMode waits for a terminal that does not
// answer.
const queryTimeout = 2 * time.Second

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

// QueryMode returns the terminal mode from COLORFGBG or, if that is not set, by
// asking the terminal for its background color. It returns ModeDark if stdin or
// stderr is not a terminal, the process runs in the background, or the terminal
// does not answer. Windows terminals are not asked.
//
// Call it once at startup, before starting a Bubble Tea program or reading from
// stdin: it reads the answer from stdin and discards anything typed meanwhile.
// This normally takes a few milliseconds, but up to 2 seconds if the terminal
// does not answer.
func QueryMode() Mode {
	if mode, ok := ParseColorFGBG(os.Getenv("COLORFGBG")); ok {
		return mode
	}
	background, err := termbg.Query(os.Stdin, os.Stderr, queryTimeout)
	if err != nil {
		return ModeDark
	}
	return modeForBackground(background)
}

// modeForBackground returns ModeLight for backgrounds on which black text has
// more contrast than white text.
func modeForBackground(background color.Color) Mode {
	l := luminance(background)
	if (l+0.05)*(l+0.05) > 1.05*0.05 {
		return ModeLight
	}
	return ModeDark
}

// luminance returns the WCAG relative luminance of c, from 0 to 1.
func luminance(c color.Color) float64 {
	linear := func(channel uint32) float64 {
		v := float64(channel) / 0xffff
		if v <= 0.04045 {
			return v / 12.92
		}
		return math.Pow((v+0.055)/1.055, 2.4)
	}
	r, g, b, _ := c.RGBA()
	return 0.2126*linear(r) + 0.7152*linear(g) + 0.0722*linear(b)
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
