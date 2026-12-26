package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/inputselect"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	// Initialize theme
	theme := tokens.LoadFromTerminal(false)
	mgr := output.NewManager()

	// Define options
	options := []string{
		"Option 1: Deploy to Production",
		"Option 2: Run Tests",
		"Option 3: Build Artifacts",
		"Option 4: Exit",
	}

	// Create Selector
	sel := inputselect.New(theme, "Select an action:", options)

	// Run Selector
	selected, err := sel.Run()
	if err != nil {
		if errors.Is(err, inputselect.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "\nCancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Output result
	// Using Success color to confirm
	mgr.PrintUI("\nYou selected: " + theme.Colorize(selected, theme.Success))
}
