package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/riggd/bricks-ds/pkg/components/text_input"
	"github.com/riggd/bricks-ds/pkg/output"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.Load(false)
	mgr := output.NewManager()

	ti := text_input.New(
		theme,
		"Enter your project name:",
		text_input.WithPlaceholder("my-awesome-project"),
		text_input.WithCharLimit(40),
		text_input.WithValidate(func(s string) error {
			if strings.TrimSpace(s) == "" {
				return errors.New("project name cannot be empty")
			}
			return nil
		}),
	)

	value, err := ti.Run()
	if err != nil {
		if errors.Is(err, text_input.ErrCancelled) {
			fmt.Fprintln(os.Stderr, "\nCancelled.")
			os.Exit(130)
		}
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	mgr.PrintUI("\nProject name: " + theme.Colorize(value, theme.Success))
}
