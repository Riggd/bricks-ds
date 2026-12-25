#!/bin/bash
set -e

NAME=$1

if [ -z "$NAME" ]; then
  echo "Usage: $0 <component-name>"
  exit 1
fi

# Convert to lowercase for directory/file names
NAME_LOWER=$(echo "$NAME" | tr '[:upper:]' '[:lower:]')
# Capitalize first letter for struct name
NAME_CAP="$(tr '[:lower:]' '[:upper:]' <<< ${NAME_LOWER:0:1})${NAME_LOWER:1}"

BASE_DIR="pkg/components/${NAME_LOWER}"
EXAMPLES_DIR="${BASE_DIR}/examples"

if [ -d "$BASE_DIR" ]; then
    echo "Error: Component directory '$BASE_DIR' already exists."
    exit 1
fi

echo "Creating component: ${NAME_LOWER} (Struct: ${NAME_CAP})"

mkdir -p "$EXAMPLES_DIR"

# 1. Implementation
cat > "${BASE_DIR}/${NAME_LOWER}.go" <<EOF
package ${NAME_LOWER}

import (
	"github.com/riggd/bricks-ds/pkg/tokens"
)

// ${NAME_CAP}Variant defines the visual style of the ${NAME_LOWER}
type ${NAME_CAP}Variant string

const (
	VariantDefault ${NAME_CAP}Variant = "default"
)

// ${NAME_CAP} represents a ${NAME_LOWER} component
type ${NAME_CAP} struct {
	theme   tokens.Theme
	variant ${NAME_CAP}Variant
}

// New creates a new ${NAME_LOWER} component
func New(theme tokens.Theme, variant ${NAME_CAP}Variant) *${NAME_CAP} {
	return &${NAME_CAP}{
		theme:   theme,
		variant: variant,
	}
}

// Render returns the string representation of the component
func (c *${NAME_CAP}) Render() string {
	// TODO: Implement rendering logic
	return "TODO: ${NAME_CAP}"
}
EOF

# 2. Test
cat > "${BASE_DIR}/${NAME_LOWER}_test.go" <<EOF
package ${NAME_LOWER}_test

import (
	"testing"

	"github.com/riggd/bricks-ds/pkg/components/${NAME_LOWER}"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func TestNew(t *testing.T) {
	theme := tokens.DefaultTheme()
	c := ${NAME_LOWER}.New(theme, ${NAME_LOWER}.VariantDefault)

	if c == nil {
		t.Error("New() returned nil")
	}
}
EOF

# 3. Export Test
cat > "${BASE_DIR}/export_test.go" <<EOF
package ${NAME_LOWER}

// Export internal fields for testing if necessary
// func (c *${NAME_CAP}) Debug() string { return "debug" }
EOF

# 4. Example
cat > "${EXAMPLES_DIR}/main.go" <<EOF
package main

import (
	"fmt"

	"github.com/riggd/bricks-ds/pkg/components/${NAME_LOWER}"
	"github.com/riggd/bricks-ds/pkg/tokens"
)

func main() {
	theme := tokens.Load(false)
	c := ${NAME_LOWER}.New(theme, ${NAME_LOWER}.VariantDefault)
	
	fmt.Println(c.Render())
}
EOF

echo "Component created at ${BASE_DIR}"
