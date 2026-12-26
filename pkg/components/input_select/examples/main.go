package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/input_select"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	// Initialize theme
	theme := tokens.Load(false)
	mgr := output.NewManager()

	// Define options
	options := []string{
		"Option 1: Deploy to Production",
		"Option 2: Run Tests",
		"Option 3: Build Artifacts",
		"Option 4: Exit",
	}

	// Create Selector
	sel := input_select.New(theme, "Select an action:", options)

	// Run Selector
	selected, err := sel.Run()
	if err != nil {
		if errors.Is(err, input_select.ErrCancelled) {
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
