package main

import (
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
