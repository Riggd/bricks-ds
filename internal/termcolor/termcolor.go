// Package termcolor writes styled text using only the colors its destination
// supports.
package termcolor

import (
	"io"
	"os"
	"slices"
	"strings"

	"github.com/charmbracelet/colorprofile"
)

// NewWriter returns a writer that downgrades colors to what w supports, and
// removes all escape sequences if w is not a terminal. CLICOLOR_FORCE=1 keeps
// colors in that case.
//
// NO_COLOR is ignored because tokens.Load already applies it to the theme, and
// an explicit --no-color=false must be able to override it.
//
// Detecting the supported colors can be slow, so reuse the returned writer.
func NewWriter(w io.Writer) *colorprofile.Writer {
	env := slices.DeleteFunc(os.Environ(), func(kv string) bool {
		return strings.HasPrefix(kv, "NO_COLOR=")
	})
	return colorprofile.NewWriter(w, env)
}
