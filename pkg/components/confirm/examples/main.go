package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/confirm"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.LoadFromTerminal(false)
	mgr := output.NewManager()

	c := confirm.New(
		theme,
		"Deploy changes to production?",
		confirm.WithDefault(false),
		confirm.WithAffirmative("Deploy"),
		confirm.WithNegative("Abort"),
	)

	ok, err := c.Run()
	if err != nil {
		if errors.Is(err, confirm.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "\nCancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if ok {
		mgr.PrintUI("\nConfirmed: " + theme.Colorize("Deploying to production", theme.Success))
		return
	}
	mgr.PrintUI("\nDeclined: " + theme.Colorize("Deployment aborted", theme.Warning))
}
