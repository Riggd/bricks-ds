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

func resolveTheme(noColor bool, noColorChanged bool, modeFlag string) (tokens.Theme, error) {
	mode, err := tokens.ParseMode(modeFlag)
	if err != nil {
		return tokens.Theme{}, err
	}
	resolved := tokens.ResolveMode(mode)
	if noColorChanged && !noColor {
		// An explicit --no-color=false overrides NO_COLOR.
		return tokens.ThemeForMode(resolved), nil
	}
	return tokens.LoadForMode(noColor, resolved), nil
}

func newRootCmd() *cobra.Command {
	var (
		noColor  bool
		modeFlag string
	)

	cmd := &cobra.Command{
		Use:   "bricks-ds",
		Short: "Bricks-DS TUI Kit",
		Long:  `A Design System for Terminal User Interfaces.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			theme, err := resolveTheme(noColor, cmd.Flags().Changed("no-color"), modeFlag)
			if err != nil {
				return err
			}
			mgr := output.NewManager()

			if theme.IsColor {
				mgr.PrintUI(fmt.Sprintf("Starting TUI Kit (Color: %v, Mode: %s)", theme.IsColor, theme.Mode))
				paintedPrimary := theme.Colorize(theme.Primary, theme.Primary)
				paintedAccent := theme.Colorize(theme.Accent, theme.Accent)
				mgr.PrintUI(fmt.Sprintf("Primary Color: %s", paintedPrimary))
				mgr.PrintUI(fmt.Sprintf("Accent Color: %s", paintedAccent))
			} else {
				mgr.PrintUI(fmt.Sprintf("Starting TUI Kit (Color: %v)", theme.IsColor))
			}
			return nil
		},
	}

	cmd.PersistentFlags().BoolVar(&noColor, "no-color", false, "Disable color output")
	cmd.PersistentFlags().StringVar(&modeFlag, "mode", string(tokens.ModeAuto), "Color mode: auto, dark, or light")
	return cmd
}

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

	if err := newRootCmd().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
