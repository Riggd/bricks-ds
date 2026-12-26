package main

import (
	"fmt"
	"os"
	"time"

	"github.com/riggd/bricks-ds/pkg/components/spinner"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	// 1. Initialize Theme
	theme := tokens.LoadFromTerminal(false)

	// Define all variants to demonstrate
	variants := []struct {
		name    string
		variant spinner.Variant
	}{
		{"Dots", spinner.VariantDots},
		{"Line", spinner.VariantLine},
		{"MiniDots", spinner.VariantMiniDots},
		{"Pulse", spinner.VariantPulse},
	}

	fmt.Fprintln(os.Stderr, "Starting spinner showcase...")
	fmt.Fprintln(os.Stderr, "----------------------------")

	for _, v := range variants {
		fmt.Fprintf(os.Stderr, "Demonstrating %s variant:\n", v.name)

		s := spinner.New(theme, v.variant)
		s.Start(fmt.Sprintf("Loading with %s...", v.name))

		time.Sleep(2 * time.Second)

		s.Stop()
		fmt.Fprintln(os.Stderr, " Done.")
		fmt.Fprintln(os.Stderr)
	}

	fmt.Fprintln(os.Stderr, "Showcase complete!")
}
