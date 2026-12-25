package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/confirm"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.Load(false)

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
		fmt.Fprintf(os.Stderr, "\nConfirmed: %s\n", theme.Colorize("Deploying to production", theme.Success))
		return
	}
	fmt.Fprintf(os.Stderr, "\nDeclined: %s\n", theme.Colorize("Deployment aborted", theme.Warning))
}
