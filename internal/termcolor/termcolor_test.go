package termcolor_test

import (
	"bytes"
	"io"
	"strings"
	"testing"

	"github.com/riggd/bricks-ds/internal/termcolor"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestNewWriter(t *testing.T) {
	text := "\r" + tokens.DefaultTheme().Colorize("hi", "#A166FF") + "\n"

	for _, tc := range []struct {
		name string
		env  map[string]string
		want string // expected color sequence, or "" for plain text
	}{
		{"not a terminal", nil, ""},
		{"256 colors", map[string]string{"TTY_FORCE": "1"}, "\x1b[38;5;"},
		{"16 colors", map[string]string{"TTY_FORCE": "1", "TERM": "ansi"}, "\x1b[9"},
		{"TrueColor", map[string]string{"TTY_FORCE": "1", "COLORTERM": "truecolor"}, "\x1b[38;2;161;102;255m"},
		{"dumb terminal", map[string]string{"TTY_FORCE": "1", "TERM": "dumb"}, ""},
		{"NO_COLOR is left to the theme", map[string]string{"TTY_FORCE": "1", "NO_COLOR": "1"}, "\x1b[38;5;"},
		{"forced", map[string]string{"CLICOLOR_FORCE": "1", "COLORTERM": "truecolor"}, "\x1b[38;2;"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// Terminals and CI systems set these; start from a known state.
			for _, name := range []string{
				"CLICOLOR", "CLICOLOR_FORCE", "COLORTERM", "GOOGLE_CLOUD_SHELL",
				"NO_COLOR", "TERMINFO", "TERMINFO_DIRS", "TMUX", "TTY_FORCE", "WT_SESSION",
			} {
				t.Setenv(name, "")
			}
			t.Setenv("TERM", "xterm-256color")
			for name, value := range tc.env {
				t.Setenv(name, value)
			}

			var buf bytes.Buffer
			if _, err := io.WriteString(termcolor.NewWriter(&buf), text); err != nil {
				t.Fatal(err)
			}
			got := buf.String()
			if tc.want == "" {
				if got != "\rhi\n" {
					t.Fatalf("got %q, want plain text", got)
				}
				return
			}
			if !strings.Contains(got, tc.want) || !strings.Contains(got, "hi") {
				t.Fatalf("got %q, want it to contain %q", got, tc.want)
			}
		})
	}
}
