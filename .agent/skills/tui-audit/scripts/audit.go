package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type Violation struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Severity string `json:"severity"`
	Message  string `json:"message"`
}

func main() {
	var violations []Violation

	// Regex patterns
	ansiRegex := regexp.MustCompile(`\\x1b\[`)
	// Look for fmt.Print that likely goes to stdout (not Fprint, Scent, etc)
	// This is a naive check but good for a scaffold
	stdoutRegex := regexp.MustCompile(`fmt\.Print(f|ln)?\(`)

	dirs := []string{"./pkg", "./cmd"}

	for _, dir := range dirs {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !info.IsDir() && strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go") {
				content, err := os.ReadFile(path)
				if err != nil {
					return nil // Skip unreadable
				}

				lines := strings.Split(string(content), "\n")
				for i, line := range lines {
					// Check ANSI
					if ansiRegex.MatchString(line) {
						violations = append(violations, Violation{
							File:     path,
							Line:     i + 1,
							Severity: "CRITICAL",
							Message:  "Hardcoded ANSI detected",
						})
					}

					// Check Stdout
					if stdoutRegex.MatchString(line) {
						// Filter out legitimate uses if any, or just warn
						// For now, ANY direct print is suspicious in this strict system
						violations = append(violations, Violation{
							File:     path,
							Line:     i + 1,
							Severity: "WARNING",
							Message:  "Direct stdout usage detected (verify if this should be Stderr)",
						})
					}
				}
			}
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error walking %s: %v\n", dir, err)
		}
	}

	output, _ := json.MarshalIndent(violations, "", "  ")
	fmt.Println(string(output))
}
