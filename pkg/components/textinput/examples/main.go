package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/riggd/bricks-ds/pkg/components/textinput"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.LoadFromTerminal(false)
	mgr := output.NewManager()

	ti := textinput.New(
		theme,
		"Enter your project name:",
		textinput.WithPlaceholder("my-awesome-project"),
		textinput.WithCharLimit(40),
		textinput.WithValidate(func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("project name cannot be empty")
			}
			return nil
		}),
	)

	value, err := ti.Run()
	if err != nil {
		if errors.Is(err, textinput.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "\nCancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	mgr.PrintUI("\nProject name: " + theme.Colorize(value, theme.Success))
}
