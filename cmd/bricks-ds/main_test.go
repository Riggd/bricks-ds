package main

import (
	"bytes"
	"os"
	"strings"
	"syscall"
	"testing"

	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestResolveTheme(t *testing.T) {
	tests := []struct {
		name           string
		envNoColor     string
		envColorFGBG   string
		noColor        bool
		noColorChanged bool
		modeFlag       string
		wantColor      bool
		wantMode       tokens.Mode
		wantErr        bool
	}{
		{
			name:      "auto defaults to dark",
			modeFlag:  "auto",
			wantColor: true,
			wantMode:  tokens.ModeDark,
		},
		{
			name:         "auto detects light from COLORFGBG",
			envColorFGBG: "0;15",
			modeFlag:     "auto",
			wantColor:    true,
			wantMode:     tokens.ModeLight,
		},
		{
			name:         "explicit dark overrides light COLORFGBG",
			envColorFGBG: "0;15",
			modeFlag:     "dark",
			wantColor:    true,
			wantMode:     tokens.ModeDark,
		},
		{
			name:      "explicit light overrides default dark",
			modeFlag:  "light",
			wantColor: true,
			wantMode:  tokens.ModeLight,
		},
		{
			name:       "NO_COLOR disables color",
			envNoColor: "1",
			modeFlag:   "light",
			wantColor:  false,
		},
		{
			name:           "explicit --no-color=false overrides NO_COLOR and preserves mode",
			envNoColor:     "1",
			noColor:        false,
			noColorChanged: true,
			modeFlag:       "light",
			wantColor:      true,
			wantMode:       tokens.ModeLight,
		},
		{
			name:           "explicit --no-color=true disables color",
			noColor:        true,
			noColorChanged: true,
			modeFlag:       "dark",
			wantColor:      false,
		},
		{
			name:     "invalid mode returns error",
			modeFlag: "invalid",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("NO_COLOR", tt.envNoColor)
			t.Setenv("COLORFGBG", tt.envColorFGBG)

			got, err := resolveTheme(tt.noColor, tt.noColorChanged, tt.modeFlag)
			if (err != nil) != tt.wantErr {
				t.Fatalf("resolveTheme() err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if got.IsColor != tt.wantColor {
				t.Errorf("IsColor = %v, want %v", got.IsColor, tt.wantColor)
			}
			if tt.wantColor && got.Mode != tt.wantMode {
				t.Errorf("Mode = %q, want %q", got.Mode, tt.wantMode)
			}
		})
	}
}

func TestRootCmd_Errors(t *testing.T) {
	tests := []struct {
		name, want string
		args       []string
	}{
		{"unknown argument", `unknown command "foo"`, []string{"foo"}},
		{"unknown flag", "unknown flag: --nope", []string{"--nope"}},
		{"invalid mode", "neon", []string{"--mode", "neon"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out bytes.Buffer
			cmd := newRootCmd()
			cmd.SetArgs(tt.args)
			cmd.SetOut(&out)
			cmd.SetErr(&out)

			err := cmd.Execute()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("Execute() error = %v, want it to contain %q", err, tt.want)
			}
			// main prints the error, so the command must not.
			if out.Len() != 0 {
				t.Errorf("Execute() printed %q, want nothing", out.String())
			}
		})
	}
}

func TestRootCmd_Version(t *testing.T) {
	old := version
	version = "1.2.3"
	t.Cleanup(func() { version = old })

	var out bytes.Buffer
	cmd := newRootCmd()
	cmd.SetArgs([]string{"--version"})
	cmd.SetOut(&out)
	if err := cmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if want := "bricks-ds version 1.2.3\n"; out.String() != want {
		t.Errorf("--version printed %q, want %q", out.String(), want)
	}
}

func TestDescribeSignal(t *testing.T) {
	tests := []struct {
		sig  os.Signal
		name string
		code int
	}{
		{os.Interrupt, "SIGINT", 130},
		{syscall.SIGTERM, "SIGTERM", 143},
	}
	for _, tt := range tests {
		if name, code := describeSignal(tt.sig); name != tt.name || code != tt.code {
			t.Errorf("describeSignal(%v) = %q, %d, want %q, %d", tt.sig, name, code, tt.name, tt.code)
		}
	}
}
