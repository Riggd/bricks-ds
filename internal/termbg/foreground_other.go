//go:build !unix

package termbg

import "os"

func inForeground(*os.File) bool {
	return true
}
