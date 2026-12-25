package main

import "testing"

func TestScan(t *testing.T) {
	tests := []struct {
		name, path, line, want string
	}{
		{"hex escape", "pkg/components/x/x.go", `"\x1b[K"`, "CRITICAL"},
		{"octal escape", "pkg/components/x/x.go", `"\033[K"`, "CRITICAL"},
		{"unicode escape", "pkg/components/x/x.go", `"\u001B[K"`, "CRITICAL"},
		{"allowed in tokens", "pkg/tokens/tokens.go", `"\x1b[0m"`, ""},
		{"allowed in ansi", "internal/ansi/ansi.go", `"\x1b[K"`, ""},
		{"stdout", "cmd/x/main.go", `fmt.Println("hi")`, "WARNING"},
		{"stderr", "cmd/x/main.go", `fmt.Fprintln(os.Stderr, "hi")`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ""
			if v := scan(tt.path, tt.line); len(v) > 0 {
				got = v[0].Severity
			}
			if got != tt.want {
				t.Errorf("scan() severity = %q, want %q", got, tt.want)
			}
		})
	}
}
