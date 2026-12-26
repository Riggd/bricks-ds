package main

import (
	"errors"
	"fmt"
	"os"
	"os/signal"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/riggd/bricks-ds/pkg/components"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"

	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// version is set by GoReleaser.
var version = ""

// buildVersion returns the release version, or for other builds the module
// version that Go recorded, such as the tag used with go install.
func buildVersion() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok && info.Main.Version != "" {
		return strings.TrimPrefix(info.Main.Version, "v")
	}
	return "unknown"
}

func resolveTheme(noColor bool, noColorChanged bool, modeFlag string) (tokens.Theme, error) {
	mode, err := tokens.ParseMode(modeFlag)
	if err != nil {
		return tokens.Theme{}, err
	}
	if noColorChanged && !noColor {
		// An explicit --no-color=false overrides NO_COLOR.
		if mode == tokens.ModeAuto {
			mode = tokens.QueryMode()
		}
		return tokens.ThemeForMode(mode), nil
	}
	if mode == tokens.ModeAuto {
		return tokens.LoadFromTerminal(noColor), nil
	}
	return tokens.LoadForMode(noColor, mode), nil
}

func newRootCmd() *cobra.Command {
	var (
		noColor  bool
		modeFlag string
	)

	cmd := &cobra.Command{
		Use:   "bricks-ds",
		Short: "Bricks-DS TUI Kit",
		Long: `A Design System for Terminal User Interfaces.

On a terminal, bricks-ds runs an interactive demo of every component and writes
the answers to stdout as JSON. Nothing is really deployed.`,
		Args: cobra.NoArgs,
		// main prints errors.
		SilenceErrors: true,
		SilenceUsage:  true,
		Version:       buildVersion(),
		RunE: func(cmd *cobra.Command, args []string) error {
			theme, err := resolveTheme(noColor, cmd.Flags().Changed("no-color"), modeFlag)
			if err != nil {
				return err
			}
			mgr := output.NewManager()
			if term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stderr.Fd())) {
				return runDemo(theme, mgr)
			}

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

// describeSignal returns the name of sig and the exit code for it, which is
// 128 plus the signal number.
func describeSignal(sig os.Signal) (name string, exitCode int) {
	if sig == syscall.SIGTERM {
		return "SIGTERM", 143
	}
	return "SIGINT", 130
}

func main() {
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM)
	go func() {
		name, exitCode := describeSignal(<-c)
		fmt.Fprintf(os.Stderr, "\nReceived %s. Exiting...\n", name)
		os.Exit(exitCode)
	}()

	if err := newRootCmd().Execute(); err != nil {
		if errors.Is(err, components.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "Cancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}
