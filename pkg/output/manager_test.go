package output_test

import (
	"bytes"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// capture returns what fn writes to the file that target points to.
func capture(t *testing.T, target **os.File, fn func()) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := *target
	*target = w
	defer func() { *target = orig }()

	fn()
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(got)
}

func TestPrintUI(t *testing.T) {
	t.Setenv("TTY_FORCE", "")
	t.Setenv("CLICOLOR_FORCE", "")
	mgr := output.NewManager()
	colored := tokens.DefaultTheme().Colorize("hello", "#A166FF")

	// The output is captured twice to check that the manager follows os.Stderr.
	for range 2 {
		stdout := capture(t, &os.Stdout, func() {
			if got := capture(t, &os.Stderr, func() { mgr.PrintUI(colored) }); got != "hello\n" {
				t.Errorf("piped stderr = %q, want %q", got, "hello\n")
			}
		})
		if stdout != "" {
			t.Errorf("PrintUI wrote to stdout: %q", stdout)
		}
	}

	t.Setenv("CLICOLOR_FORCE", "1")
	t.Setenv("COLORTERM", "truecolor")
	t.Setenv("TERM", "xterm-256color")
	mgr = output.NewManager()
	if got := capture(t, &os.Stderr, func() { mgr.PrintUI(colored) }); got != colored+"\n" {
		t.Errorf("forced color stderr = %q, want %q", got, colored+"\n")
	}
}

func TestPrintData(t *testing.T) {
	data := "raw \x1b[31mdata\x00\xff"
	stderr := capture(t, &os.Stderr, func() {
		if got := capture(t, &os.Stdout, func() {
			if err := output.NewManager().PrintData([]byte(data)); err != nil {
				t.Errorf("PrintData() error = %v", err)
			}
		}); got != data {
			t.Errorf("stdout = %q, want %q", got, data)
		}
	})
	if stderr != "" {
		t.Errorf("PrintData wrote to stderr: %q", stderr)
	}
}

func TestCustomWriters(t *testing.T) {
	t.Setenv("TTY_FORCE", "")
	t.Setenv("CLICOLOR_FORCE", "")
	var stdout, stderr bytes.Buffer
	mgr := output.NewManager(output.WithStdout(&stdout), output.WithStderr(&stderr), nil)

	leaked := capture(t, &os.Stdout, func() {
		mgr.PrintUI(tokens.DefaultTheme().Colorize("one", "#A166FF"))
		mgr.PrintUI("two")
		if err := mgr.PrintData([]byte("data")); err != nil {
			t.Errorf("PrintData() error = %v", err)
		}
	})
	if got, want := stderr.String(), "one\ntwo\n"; got != want {
		t.Errorf("stderr = %q, want %q", got, want)
	}
	if got, want := stdout.String(), "data"; got != want {
		t.Errorf("stdout = %q, want %q", got, want)
	}
	if leaked != "" {
		t.Errorf("unexpected output on os.Stdout: %q", leaked)
	}
}

type failingWriter struct{ err error }

func (w failingWriter) Write([]byte) (int, error) { return 0, w.err }

func TestWriteErrors(t *testing.T) {
	w := failingWriter{errors.New("disk full")}
	mgr := output.NewManager(output.WithStdout(w), output.WithStderr(w))
	if err := mgr.PrintData([]byte("data")); !errors.Is(err, w.err) {
		t.Errorf("PrintData() error = %v, want %v", err, w.err)
	}
	mgr.PrintUI("must not panic")
}
