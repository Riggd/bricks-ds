package spinner

import (
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/riggd/bricks-ds/internal/ansi"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// SpinnerVariant defines the visual style of the spinner
type SpinnerVariant string

const (
	VariantDots     SpinnerVariant = "dots"
	VariantLine     SpinnerVariant = "line"
	VariantMiniDots SpinnerVariant = "minidots"
	VariantPulse    SpinnerVariant = "pulse"
)

// Spinner represents a simple terminal spinner. Start and Stop are safe for
// concurrent use.
type Spinner struct {
	mu      sync.Mutex // guards active, message, stop and done
	frames  []string
	colors  []string
	delay   time.Duration
	active  bool
	stop    chan struct{}
	done    chan struct{}
	theme   tokens.Theme
	message string
}

// New creates a new spinner component
func New(theme tokens.Theme, variant SpinnerVariant) *Spinner {
	var frames []string

	switch variant {
	case VariantLine:
		frames = []string{"-", "\\", "|", "/"}
	case VariantMiniDots:
		frames = []string{"⠋", "⠙", "⠚", "⠞", "⠖", "⠦", "⠴", "⠲", "⠳", "⠓"}
	case VariantPulse:
		frames = []string{"█", "▓", "▒", "░"}
	default: // VariantDots
		frames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}
	}

	return &Spinner{
		frames: frames,
		colors: []string{
			"#FFFFFF", // White
			"#FFFF00", // Yellow
			"#FF0000", // Red
			"#00FF00", // Green
		},
		delay: 100 * time.Millisecond,
		stop:  make(chan struct{}),
		done:  make(chan struct{}),
		theme: theme,
	}
}

// Start displays the spinner with the given message
func (s *Spinner) Start(msg string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.active {
		return
	}
	s.message = msg
	s.active = true

	// Re-initialize channels to allow restarting
	s.stop = make(chan struct{})
	s.done = make(chan struct{})

	go s.run(s.message, s.stop, s.done)
}

// Stop stops the spinner and clears the line
func (s *Spinner) Stop() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.active {
		return
	}
	s.stop <- struct{}{}
	<-s.done
	s.active = false
	// Clear the line
	fmt.Fprint(os.Stderr, "\r"+ansi.ClearLine)
}

func (s *Spinner) run(message string, stop <-chan struct{}, done chan<- struct{}) {
	i := 0
	c := 0

	for {
		select {
		case <-stop:
			close(done)
			return
		default:
			// Cycle colors every full rotation of the spinner (10 frames)
			if i > 0 && i%len(s.frames) == 0 {
				c = (c + 1) % len(s.colors)
			}

			frame := s.frames[i%len(s.frames)]
			color := s.colors[c]

			coloredFrame := s.theme.Colorize(frame, color)

			// Print to stderr to prevent interfering with stdout piping
			fmt.Fprintf(os.Stderr, "\r%s %s", coloredFrame, message)

			i++
			time.Sleep(s.delay)
		}
	}
}
