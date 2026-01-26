package main

import (
	"fmt"
	"time"

	"bricks-ds/pkg/components/spinner"
	"bricks-ds/pkg/tokens"
)

func main() {
	// 1. Initialize Theme
	theme := tokens.Load(false)

	// Define all variants to demonstrate
	variants := []struct {
		name    string
		variant spinner.SpinnerVariant
	}{
		{"Dots", spinner.VariantDots},
		{"Line", spinner.VariantLine},
		{"MiniDots", spinner.VariantMiniDots},
		{"Pulse", spinner.VariantPulse},
	}

	fmt.Println("Starting spinner showcase...")
	fmt.Println("----------------------------")

	for _, v := range variants {
		fmt.Printf("Demonstrating %s variant:\n", v.name)
		
		s := spinner.New(theme, v.variant)
		s.Start(fmt.Sprintf("Loading with %s...", v.name))
		
		time.Sleep(2 * time.Second)
		
		s.Stop()
		fmt.Println(" Done.")
		fmt.Println()
	}

	fmt.Println("Showcase complete!")
}
