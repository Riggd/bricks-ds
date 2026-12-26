//go:build unix

package termbg

import (
	"os"

	"golang.org/x/sys/unix"
)

// inForeground reports whether this process is in the foreground of terminal f.
// The system stops background processes that change a terminal's settings.
func inForeground(f *os.File) bool {
	group, err := unix.IoctlGetInt(int(f.Fd()), unix.TIOCGPGRP)
	return err == nil && group == unix.Getpgrp()
}
