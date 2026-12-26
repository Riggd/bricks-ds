package termbg

import (
	"bytes"
	"errors"
	"image/color"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

const attributes = "\x1b[?62;22c"

func TestAsk(t *testing.T) {
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	tests := []struct {
		name  string
		reply []string
		want  color.Color
	}{
		{"BEL", []string{"\x1b]11;rgb:ffff/ffff/ffff\x07" + attributes}, white},
		{"ST", []string{"\x1b]11;rgb:ffff/ffff/ffff\x1b\\" + attributes}, white},
		{"split", []string{"\x1b]11;rgb:ff", "ff/ffff/ffff\x1b", "\\\x1b[?6", "2c"}, white},
		{"typed input", []string{"yes\r\x1b[A", "\x1b]11;rgb:ffff/ffff/ffff\x07x", attributes}, white},
		{"unsupported", []string{attributes}, nil},
		{"invalid color", []string{"\x1b]11;nonsense\x07" + attributes}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r, w := pipe(t)
			go func() {
				for _, part := range tt.reply {
					_, _ = w.WriteString(part)
					time.Sleep(5 * time.Millisecond)
				}
			}()

			var query bytes.Buffer
			got, err := ask(r, &query, 10*time.Second)
			if want := ansi.RequestBackgroundColor + ansi.RequestPrimaryDeviceAttributes; query.String() != want {
				t.Errorf("query = %q, want %q", query.String(), want)
			}
			if tt.want == nil {
				if !errors.Is(err, ErrUnavailable) {
					t.Errorf("ask() = %v, %v, want ErrUnavailable", got, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if color.RGBAModel.Convert(got) != tt.want {
				t.Errorf("ask() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAsk_NoReply(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Query is not supported on Windows, where a pipe read cannot be canceled")
	}
	r, _ := pipe(t)
	start := time.Now()
	if _, err := ask(r, &bytes.Buffer{}, 50*time.Millisecond); !errors.Is(err, ErrUnavailable) {
		t.Errorf("ask() error = %v, want ErrUnavailable", err)
	}
	if elapsed := time.Since(start); elapsed > 5*time.Second {
		t.Errorf("ask() took %v, want about 50ms", elapsed)
	}
}

func TestQuery_NotTerminal(t *testing.T) {
	r, w := pipe(t)
	if _, err := Query(r, w, time.Second); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Query() error = %v, want ErrUnavailable", err)
	}
}

func pipe(t *testing.T) (r, w *os.File) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = w.Close()
		_ = r.Close()
	})
	return r, w
}
