package tokens_test

import (
	"testing"

	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestParseMode(t *testing.T) {
	tests := []struct {
		input   string
		want    tokens.Mode
		wantErr bool
	}{
		{"", tokens.ModeAuto, false},
		{"auto", tokens.ModeAuto, false},
		{"AUTO", tokens.ModeAuto, false},
		{"  dark ", tokens.ModeDark, false},
		{"Light", tokens.ModeLight, false},
		{"sepia", "", true},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := tokens.ParseMode(tt.input)
			if (err != nil) != tt.wantErr {
				t.Fatalf("ParseMode(%q) err = %v, wantErr %v", tt.input, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseMode(%q) = %q, want %q", tt.input, got, tt.want)
			}
		})
	}
}

func TestParseColorFGBG(t *testing.T) {
	tests := []struct {
		value  string
		want   tokens.Mode
		wantOK bool
	}{
		{"", "", false},
		{"15;0", tokens.ModeDark, true},
		{"7;8", tokens.ModeDark, true},
		{"0;15", tokens.ModeLight, true},
		{"0;default;15", tokens.ModeLight, true},
		{"0;7", tokens.ModeLight, true},
		{"15;2", tokens.ModeDark, true},
		{"invalid", "", false},
		{"15;99", "", false},
	}

	for _, tt := range tests {
		t.Run(tt.value, func(t *testing.T) {
			got, ok := tokens.ParseColorFGBG(tt.value)
			if ok != tt.wantOK || got != tt.want {
				t.Errorf("ParseColorFGBG(%q) = (%q, %v), want (%q, %v)", tt.value, got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestDetectMode(t *testing.T) {
	t.Setenv("COLORFGBG", "")
	if got := tokens.DetectMode(); got != tokens.ModeDark {
		t.Errorf("DetectMode() with empty COLORFGBG = %q, want %q", got, tokens.ModeDark)
	}

	t.Setenv("COLORFGBG", "0;15")
	if got := tokens.DetectMode(); got != tokens.ModeLight {
		t.Errorf("DetectMode() with COLORFGBG=0;15 = %q, want %q", got, tokens.ModeLight)
	}

	t.Setenv("COLORFGBG", "15;0")
	if got := tokens.DetectMode(); got != tokens.ModeDark {
		t.Errorf("DetectMode() with COLORFGBG=15;0 = %q, want %q", got, tokens.ModeDark)
	}
}

func TestLoadAutoDetectsMode(t *testing.T) {
	t.Setenv("NO_COLOR", "")
	t.Setenv("COLORFGBG", "0;15")

	got := tokens.Load(false)
	if !got.IsColor || got.Mode != tokens.ModeLight {
		t.Errorf("Load(false) with COLORFGBG=0;15 = {Mode:%q, IsColor:%v}, want {light, true}", got.Mode, got.IsColor)
	}
}
