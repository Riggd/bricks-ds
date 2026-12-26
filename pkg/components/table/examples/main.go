package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/riggd/bricks-ds/pkg/components/table"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.LoadFromTerminal(false)
	mgr := output.NewManager()

	cols := []table.Column{
		{Title: "ID", Width: 4},
		{Title: "Service", Width: 14},
		{Title: "Region", Width: 10},
		{Title: "Status", Width: 10},
	}

	rows := []table.Row{
		{"1", "api-gateway", "us-east-1", "healthy"},
		{"2", "auth-worker", "us-west-2", "degraded"},
		{"3", "billing-db", "eu-west-1", "healthy"},
		{"4", "cache-node", "ap-south-1", "offline"},
	}

	// Static non-interactive rendering written to os.Stderr.
	staticTable := table.New(theme, cols, rows[:2], table.WithFocused(false))
	fmt.Fprintln(os.Stderr, "Static summary:")
	mgr.PrintUI(staticTable.Render())
	fmt.Fprintln(os.Stderr)

	// Interactive row selection written to os.Stderr.
	fmt.Fprintln(os.Stderr, "Select a service (Enter to confirm, Esc/Ctrl+C to cancel):")
	selector := table.New(theme, cols, rows, table.WithHeight(6))
	selected, err := selector.Run()
	if err != nil {
		if errors.Is(err, table.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "\nCancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	mgr.PrintUI(fmt.Sprintf("\nSelected service: %s (%s)",
		theme.Colorize(selected[1], theme.Success),
		selected[3],
	))
}
