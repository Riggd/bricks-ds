package spinner_test

import (
	"bufio"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

const (
	signalHostEnv = "BRICKS_DS_TEST_SIGNAL_HOST"

	hideCursor = "\x1b[?25l"
	showCursor = "\x1b[?25h"
)

// TestSignalHost is not a test. TestSpinner_Signals runs it in a child process
// as a program that is interrupted while its spinner is running.
func TestSignalHost(t *testing.T) {
	mode := os.Getenv(signalHostEnv)
	if mode == "" {
		t.Skip("helper for TestSpinner_Signals")
	}

	var opts []spinner.Option
	signals := make(chan os.Signal, 2)
	if mode != "no handler" {
		signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	}
	if mode == "opted out" {
		opts = append(opts, spinner.WithoutSignalHandler())
	}

	s := spinner.New(tokens.MonochromeTheme(), spinner.VariantDots, opts...)
	s.SetOutput(os.Stdout)
	s.ForceTerminal()
	s.Start("working")

	want := map[string]int{"own handler": 2, "opted out": 1}[mode]
	for range want {
		select {
		case <-signals:
		case <-time.After(5 * time.Second):
			os.Exit(4)
		}
	}
	if want == 0 {
		time.Sleep(5 * time.Second)
		os.Exit(5)
	}
	s.Stop()
	select {
	case <-signals:
		os.Exit(6) // More signals than expected.
	case <-time.After(100 * time.Millisecond):
	}
	os.Exit(3)
}

func TestSpinner_Signals(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("signals cannot be sent to a process on Windows")
	}

	for _, tc := range []struct {
		mode     string
		sig      syscall.Signal
		wantExit int // expected exit code, or -1 if killed by sig
	}{
		{"no handler", syscall.SIGINT, -1},
		{"no handler", syscall.SIGTERM, -1},
		{"own handler", syscall.SIGINT, 3},
		{"opted out", syscall.SIGINT, 3},
	} {
		t.Run(tc.mode+" "+tc.sig.String(), func(t *testing.T) {
			t.Parallel()

			cmd := exec.Command(os.Args[0], "-test.run=^TestSignalHost$")
			cmd.Env = append(os.Environ(), signalHostEnv+"="+tc.mode)
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}

			// Wait until the spinner has hidden the cursor, then interrupt it.
			var out strings.Builder
			r := bufio.NewReader(stdout)
			for !strings.Contains(out.String(), hideCursor) {
				b, err := r.ReadByte()
				if err != nil {
					t.Fatalf("spinner did not hide the cursor: %v, output %q", err, out.String())
				}
				out.WriteByte(b)
			}
			if err := cmd.Process.Signal(tc.sig); err != nil {
				t.Fatal(err)
			}
			rest, err := io.ReadAll(r)
			if err != nil {
				t.Fatal(err)
			}
			out.Write(rest)
			_ = cmd.Wait()

			if got := cmd.ProcessState.ExitCode(); got != tc.wantExit {
				t.Errorf("exit code = %d, want %d", got, tc.wantExit)
			}
			if tc.wantExit == -1 {
				if ws, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); !ok || ws.Signal() != tc.sig {
					t.Errorf("process state = %v, want killed by %v", cmd.ProcessState, tc.sig)
				}
			}
			if s := out.String(); strings.LastIndex(s, showCursor) < strings.LastIndex(s, hideCursor) {
				t.Errorf("cursor left hidden: %q", s)
			}
		})
	}
}
