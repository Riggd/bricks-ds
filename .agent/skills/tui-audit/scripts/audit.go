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

var (
	// Escape character written as \x1b, \033 or \u001b, or as a raw byte.
	ansiRegex = regexp.MustCompile(`(?i)(\\x1b|\\033|\\u001b|\x1b)`)
	// Look for fmt.Print that goes to stdout (not Fprint).
	stdoutRegex = regexp.MustCompile(`fmt\.Print(f|ln)?\(`)
	// The only packages allowed to define escape sequences.
	ansiAllowed = []string{"pkg/tokens/", "internal/ansi/"}
)

// scan returns the violations in one file. path is slash-separated and
// relative to the repository root.
func scan(path, content string) []Violation {
	var violations []Violation
	allowANSI := false
	for _, dir := range ansiAllowed {
		if strings.HasPrefix(path, dir) {
			allowANSI = true
		}
	}

	for i, line := range strings.Split(content, "\n") {
		if !allowANSI && ansiRegex.MatchString(line) {
			violations = append(violations, Violation{
				File:     path,
				Line:     i + 1,
				Severity: "CRITICAL",
				Message:  "Hardcoded ANSI detected",
			})
		}
		if stdoutRegex.MatchString(line) {
			violations = append(violations, Violation{
				File:     path,
				Line:     i + 1,
				Severity: "WARNING",
				Message:  "Direct stdout usage detected (verify if this should be Stderr)",
			})
		}
	}
	return violations
}

func main() {
	violations := []Violation{}
	failed := false

	for _, dir := range []string{"pkg", "cmd", "internal"} {
		err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
				return nil
			}
			content, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			violations = append(violations, scan(filepath.ToSlash(path), string(content))...)
			return nil
		})
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error walking %s: %v\n", dir, err)
			failed = true
		}
	}

	output, _ := json.MarshalIndent(violations, "", "  ")
	fmt.Println(string(output))

	for _, v := range violations {
		if v.Severity == "CRITICAL" {
			failed = true
		}
	}
	if failed {
		os.Exit(1)
	}
}
