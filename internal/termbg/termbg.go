// Package termbg asks the terminal for its background color.
package termbg

import (
	"errors"
	"fmt"
	"image/color"
	"io"
	"os"
	"runtime"
	"strings"
	"time"

	"github.com/charmbracelet/x/ansi"
	"github.com/muesli/cancelreader"
	"golang.org/x/term"
)

// ErrUnavailable is returned by Query if the terminal cannot be asked or does
// not report its background color.
var ErrUnavailable = errors.New("terminal background color is not available")

// Query returns the background color of the terminal that in and out belong
// to. It waits up to timeout for a reply, and discards other input that arrives
// in the meantime. It is not supported on Windows.
func Query(in, out *os.File, timeout time.Duration) (color.Color, error) {
	if runtime.GOOS == "windows" || os.Getenv("TERM") == "dumb" ||
		!term.IsTerminal(int(in.Fd())) || !term.IsTerminal(int(out.Fd())) ||
		!inForeground(in) {
		return nil, ErrUnavailable
	}

	// Raw mode keeps the reply from being echoed or held until Enter.
	state, err := term.MakeRaw(int(in.Fd()))
	if err != nil {
		return nil, fmt.Errorf("set raw mode: %w", err)
	}
	defer func() { _ = term.Restore(int(in.Fd()), state) }()

	return ask(in, out, timeout)
}

// ask sends the query to out and reads the reply from in.
func ask(in io.Reader, out io.Writer, timeout time.Duration) (color.Color, error) {
	reader, err := cancelreader.NewReader(in)
	if err != nil {
		return nil, fmt.Errorf("read terminal: %w", err)
	}
	defer func() { _ = reader.Close() }()

	// Practically every terminal answers the second query, so one that does not
	// know the first is detected without waiting for the timeout.
	if _, err := io.WriteString(out, ansi.RequestBackgroundColor+ansi.RequestPrimaryDeviceAttributes); err != nil {
		return nil, fmt.Errorf("query terminal: %w", err)
	}

	timer := time.AfterFunc(timeout, func() { reader.Cancel() })
	defer timer.Stop()

	var reply []byte
	chunk := make([]byte, 256)
	for {
		n, readErr := reader.Read(chunk)
		reply = append(reply, chunk[:n]...)
		background, done := parseReply(reply)
		if !done && readErr == nil {
			continue
		}
		if background == nil {
			return nil, ErrUnavailable
		}
		return background, nil
	}
}

// parseReply returns the background color in reply, or nil if there is none. It
// reports done once the reply to the last query has arrived.
func parseReply(reply []byte) (background color.Color, done bool) {
	parser := ansi.GetParser()
	defer ansi.PutParser(parser)

	for len(reply) > 0 {
		seq, _, n, state := ansi.DecodeSequence(reply, ansi.NormalState, parser)
		if state != ansi.NormalState || n == 0 {
			break // incomplete
		}
		reply = reply[n:]

		switch {
		case ansi.HasOscPrefix(seq) && parser.Command() == 11:
			if _, value, ok := strings.Cut(string(parser.Data()), ";"); ok {
				background = ansi.XParseColor(value)
			}
		case ansi.HasCsiPrefix(seq) && parser.Command() == ansi.Command('?', 0, 'c'):
			return background, true
		}
	}
	return background, false
}
