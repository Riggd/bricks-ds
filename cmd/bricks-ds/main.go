package main

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"

	"github.com/spf13/cobra"
)

var (
	noColor bool
)

func main() {
	// SIGINT Trap
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		<-c
		// Restore cursor or any terminal cleanup here
		// For now we just print to stderr
		fmt.Fprintln(os.Stderr, "\nReceived SIGINT. Exiting...")
		os.Exit(130)
	}()

	rootCmd := &cobra.Command{
		Use:   "bricks-ds",
		Short: "Bricks-DS TUI Kit",
		Long:  `A Design System for Terminal User Interfaces.`,
		Run: func(cmd *cobra.Command, args []string) {
			// Example usage
			theme := tokens.Load(noColor)
			if cmd.Flags().Changed("no-color") && !noColor {
				// An explicit --no-color=false overrides NO_COLOR.
				theme = tokens.DefaultTheme()
			}
			mgr := output.NewManager()

			mgr.PrintUI(fmt.Sprintf("Starting TUI Kit (Color: %v)", theme.IsColor))
			if theme.IsColor {
				// We paint the actual hex code string with its own color
				painted := theme.Colorize(theme.Primary, theme.Primary)
				mgr.PrintUI(fmt.Sprintf("Primary Color: %s", painted))
			}
		},
	}

	rootCmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable color output")

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
