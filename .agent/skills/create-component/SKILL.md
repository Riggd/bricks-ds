---
name: create-component
description: scaffolding for a new bricks-ds component
---

# create-component

This skill creates the boilerplate structure for a new component in `pkg/components`.

## Usage

To create a new component, run the `create.sh` script with the component name as an argument.

```bash
./.agent/skills/create-component/scripts/create.sh <component-name>
```

Example:
```bash
./.agent/skills/create-component/scripts/create.sh button
```

## What it does

1. Creates specific directories in `pkg/components/<component-name>`:
   - `pkg/components/<component-name>/`
   - `pkg/components/<component-name>/examples`

2. Generates the following boilerplate files:
   - `<component-name>.go`: Main implementation file.
   - `<component-name>_test.go`: Unit tests.
   - `export_test.go`: Export file for white-box testing.
   - `examples/main.go`: Example usage of the component.

3. The generated code uses the `github.com/riggd/bricks-ds/pkg/tokens` package for theming.
