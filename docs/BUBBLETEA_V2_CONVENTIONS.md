# Bubble Tea v2 Conventions for Bricks-DS

> Reference guide for Phase 2 (`v0.2`) component migrations (`inputselect`, `spinner`, `internal/testutil`, and `.agent/skills/create-component`) and future Phase 3 components.
>
> All APIs below are verified directly against the pinned module versions in `go.mod`.

---

## 1. Pinned Modules & Verified Import Paths

| Library | Module & Version (`go.mod`) | Package Alias / Import Path | Notes |
|---|---|---|---|
| **Bubble Tea v2** | `charm.land/bubbletea/v2` `v2.4.1` | `tea "charm.land/bubbletea/v2"` | Core Elm Architecture runtime (`Model`, `View`, `Program`, `KeyPressMsg`, `Cmd`, `Msg`). |
| **Lip Gloss v2** | `charm.land/lipgloss/v2` `v2.1.1` | `"charm.land/lipgloss/v2"` | Terminal styling (`Style`, `NewStyle`, `Color`, `NoColor`, layout helpers). |
| **Bubbles v2** | `charm.land/bubbles/v2` `v2.2.2` | e.g. `"charm.land/bubbles/v2/spinner"` | Pre-built Bubble Tea v2 sub-models (`spinner`, `textinput`, `progress`, `table`, `key`, etc.). |
| **Color Profile** | `github.com/charmbracelet/colorprofile` `v0.4.3` | `"github.com/charmbracelet/colorprofile"` | `Profile` constants (`ASCII`, `NoTTY`, `ANSI`, `ANSI256`, `TrueColor`) for `tea.WithColorProfile`. |

> **Go Toolchain Note:** `charm.land/bubbles/v2@v2.2.2` declares `go 1.26.0`, so `go.mod` uses `go 1.26.0`. Also, some unused `bubbles/v2` subpackages (such as `filepicker`, `textinput`, `list`, and `progress`) bring additional transitive dependencies; run `go get charm.land/bubbles/v2/<subpkg>@v2.2.2` when adopting a new subpackage in Phase 3.

---

## 2. Verified `tea.Model` & Key Handling (v2 APIs)

### 2.1 `tea.Model` Interface

In Bubble Tea v2, `View()` returns `tea.View` instead of `string`:

```go
type Model interface {
	Init() tea.Cmd
	Update(tea.Msg) (tea.Model, tea.Cmd)
	View() tea.View
}
```

Create views with `tea.NewView(s string) tea.View` or construct `tea.View{}` and call `v.SetContent(s)`:

```go
func (m model) View() tea.View {
	return tea.NewView(m.renderContent())
}
```

Key `tea.View` fields relevant to Bricks-DS:
- `Content string`: rendered terminal output (styled string).
- `Cursor *tea.Cursor`: declarative cursor positioning/visibility (replaces manual cursor hide/show escapes inside Bubble Tea programs; `tea.NewView` hides the cursor by default unless `Cursor` is non-nil).
- `AltScreen bool`: declarative alternate-screen toggle (replaces `tea.WithAltScreen()` / `tea.EnterAltScreen`). Inline Bricks-DS components like `inputselect` and `spinner` leave `AltScreen: false`.

### 2.2 Sub-Models (`charm.land/bubbles/v2`)

Sub-models in `bubbles/v2` (such as `charm.land/bubbles/v2/spinner.Model`) return `string` from `View()` so they can be composed into a parent `tea.Model`'s `tea.View`:

```go
// Verified charm.land/bubbles/v2/spinner API:
func New(opts ...Option) Model
func WithSpinner(s Spinner) Option
func WithStyle(style lipgloss.Style) Option
func (m Model) ID() int
func (m Model) Tick() tea.Msg            // Matches tea.Cmd directly: pass m.spinner.Tick
func (m Model) Update(msg tea.Msg) (Model, tea.Cmd)
func (m Model) View() string
```

Note that `m.spinner.Tick` has signature `func (m Model) Tick() tea.Msg`, which satisfies `type Cmd func() Msg` directly (`return m.spinner.Tick` in `Init()`).

### 2.3 Key Messages (`tea.KeyPressMsg` vs `tea.KeyMsg`)

In Bubble Tea v2, `tea.KeyMsg` is an **interface** (`fmt.Stringer` + `Key() tea.Key`) covering both `tea.KeyPressMsg` and `tea.KeyReleaseMsg`. Handle `tea.KeyPressMsg` in `Update` so key presses are not processed twice if key release events are enabled:

```go
switch msg := msg.(type) {
case tea.KeyPressMsg:
	switch msg.String() {
	case "ctrl+c":
		m.cancelled = true
		return m, send(CancelledMsg{}) // never tea.Quit, see section 5.2
	case "enter":
		m.done = true
		return m, send(DoneMsg{Value: m.value})
	case "up", "k":
		m.moveUp()
	case "down", "j":
		m.moveDown()
	case "space": // Note: v2 uses "space" (not " ")
		// ...
	}
}
```

For structural matching (or constructing synthetic test messages), use `tea.KeyPressMsg` / `tea.Key` fields:
- `Code rune` (`tea.KeyEnter`, `tea.KeyUp`, `tea.KeyDown`, `tea.KeyEsc`, `tea.KeySpace`, or printable rune e.g. `'c'`, `'q'`)
- `Mod tea.KeyMod` (`tea.ModCtrl`, `tea.ModAlt`, `tea.ModShift`, etc.)
- `Text string` (populated for printable characters)

Example synthetic key messages in tests:
- `tea.KeyPressMsg{Code: tea.KeyDown}`
- `tea.KeyPressMsg{Code: tea.KeyEnter}`
- `tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}` (`String()` is `"ctrl+c"`)

---

## 3. Integrating `tokens.Theme` with Lip Gloss v2 & `NO_COLOR`

### 3.1 Style Construction Rule

> The helpers in this section, and the standalone runner described in section 5, are implemented in `internal/tui` (`StyleFor`, `ColorFor`, `ColorProfileOption`, `Wrap`, `Send`, `Run`). Use them instead of copying the snippets.

`lipgloss.Style.Render(...)` in `charm.land/lipgloss/v2` embeds ANSI color escape sequences whenever `.Foreground(...)` or `.Background(...)` is set to a color (other than `lipgloss.NoColor{}`).

Therefore, components **must** gate color styling on `theme.IsColor` so that:
1. Direct `View()` calls in unit tests with `tokens.MonochromeTheme()` or `NO_COLOR=1` emit **zero** ANSI color codes.
2. Adaptive dark/light hex colors from `tokens.Theme` (`Primary`, `Secondary`, `Accent`, `Text`, `Success`, `Warning`, `Error`) are applied cleanly via `lipgloss.Color(hex)`:

```go
func styleFor(theme tokens.Theme, hexColor string) lipgloss.Style {
	s := lipgloss.NewStyle()
	if theme.IsColor && hexColor != "" {
		s = s.Foreground(lipgloss.Color(hexColor))
	}
	return s
}
```

For raw `color.Color` values (e.g., `tea.Cursor.Color`), use:

```go
func colorFor(theme tokens.Theme, hexColor string) color.Color {
	if !theme.IsColor || hexColor == "" {
		return lipgloss.NoColor{}
	}
	return lipgloss.Color(hexColor)
}
```

### 3.2 `tea.Program` Color Profile & `--no-color=false` Precedence

In `.agent/rules/tui-standards.md`, `--no-color=false` explicitly overrides `NO_COLOR` in the environment, and `--no-color` / `NO_COLOR=1` disables color (`theme.IsColor == false`).

Because `tea.NewProgram` defaults to `colorprofile.Detect(output, environ)` (which checks `os.Getenv("NO_COLOR")` and whether `output` is a TTY):
- When `!theme.IsColor`: pass `tea.WithColorProfile(colorprofile.ASCII)` so the Bubble Tea renderer strips any ANSI color escapes as well.
- When `theme.IsColor` and `os.Getenv("NO_COLOR") != ""` (the `--no-color=false` override case): pass `tea.WithColorProfile(colorprofile.TrueColor)` (or filter `NO_COLOR` via `tea.WithEnvironment(...)`) so Bubble Tea does not suppress the user's explicit `--no-color=false` override.
- Otherwise, let Bubble Tea auto-detect the terminal's profile from `out` and `os.Environ()`.

Helper pattern for `ProgramOption`s:

```go
func colorProfileOption(theme tokens.Theme) tea.ProgramOption {
	if !theme.IsColor {
		return tea.WithColorProfile(colorprofile.ASCII)
	}
	if os.Getenv("NO_COLOR") != "" {
		// Explicit --no-color=false override while NO_COLOR is set in env.
		return tea.WithColorProfile(colorprofile.TrueColor)
	}
	return func(*tea.Program) {}
}
```

---

## 4. Output Stream Discipline

Per `.agent/rules/tui-standards.md`:
- **Stdout (`os.Stdout`)** is strictly for machine-readable output (`pkg/output.Manager.PrintData`).
- **Stderr (`os.Stderr`)** is for all TUI rendering, prompts, spinners, and logs (`pkg/output.Manager.PrintUI`).

**Critical Bubble Tea v2 Default:** `tea.NewProgram(model)` defaults its output writer to `os.Stdout`.

Every Bricks-DS component **must**:
1. Default its internal `out io.Writer` field to `os.Stderr` in `New(...)`.
2. Always pass `tea.WithOutput(c.out)` to `tea.NewProgram(...)`.
3. Write styled text outside a `tea.Program` through `internal/termcolor` (or `output.Manager.PrintUI`), which removes or downgrades colors the destination does not support.
4. Never use `fmt.Print`, `fmt.Printf`, or `fmt.Println` in `pkg/`, `cmd/`, or `internal/` (only `fmt.Fprint*` targeting `c.out` / `os.Stderr`, or `pkg/output.Manager`).

---

## 5. Non-TTY Detection, `Ctrl+C`, `ErrCancelled`, and Exit Code `130`

### 5.1 Non-TTY Detection (`ErrNotTerminal`)

In Bubble Tea v2, if `WithInput` is omitted or `os.Stdin` is not a terminal, `Program.Run()` attempts `tea.OpenTTY()` (`/dev/tty`). Additionally, if a piped `*os.File` is passed via `tea.WithInput(r)`, Bubble Tea would start rendering to `out` before failing.

Interactive components (such as `inputselect.Selector`) **must** check terminal status **before** constructing or running `tea.Program`, preserving zero output on piped input:

```go
if f, ok := s.in.(*os.File); ok {
	if !term.IsTerminal(int(f.Fd())) {
		return "", ErrNotTerminal
	}
}
```

(Using `golang.org/x/term.IsTerminal(int(f.Fd()))` or `github.com/charmbracelet/x/term.IsTerminal(f.Fd())`.)

### 5.2 `Ctrl+C`, `ErrCancelled`, and Exit Code `130`

1. **Inside `Update`:**
   - Match `tea.KeyPressMsg` with `"ctrl+c"` (and `tea.InterruptMsg`), set `m.cancelled = true`, and return a command that sends the component's `CancelledMsg`. Send `DoneMsg` with the result on completion.
   - A `Model` must never return `tea.Quit`: it would close the whole program when embedded. The standalone wrapper's `runModel` returns `tea.Quit` once the model is done or cancelled.
   - Note: `tea.Quit` cleanly restores terminal state and cursor visibility on exit.
2. **In standalone `Run()`:**
   - Validate the component's own preconditions (such as `ErrNoOptions`), then call `tui.Run`. It checks that input and output are terminals, quits once the model is done or cancelled, and returns `components.ErrNotTerminal` or `components.ErrCancelled`:
     ```go
     final, err := tui.Run(NewModel(s.theme, s.prompt, s.options), s.theme, s.in, s.out, s.opts...)
     if err != nil {
         return "", err
     }
     return final.Selected(), nil
     ```
   - Define the package's `ErrCancelled` and `ErrNotTerminal` as aliases of the errors in `pkg/components`, so that callers can check any component with `errors.Is(err, components.ErrCancelled)`.
3. **In CLI entrypoints (`cmd/`, `examples/`):**
   - When `errors.Is(err, ErrCancelled)` or `errors.Is(err, tea.ErrInterrupted)`, exit with status code `130` (`os.Exit(130)`).
   - **Signal handler caution:** Bubble Tea's `Program.Run()` installs its own `SIGINT` handler (unless `tea.WithoutSignalHandler()` / `tea.WithoutSignals()` is passed) and restores raw mode/cursor before returning `tea.ErrInterrupted`. Do not call `os.Exit(130)` asynchronously from a separate `signal.Notify` goroutine while a `tea.Program` is active, as that races with Bubble Tea's terminal restoration. Let `Program.Run()` finish restoring the terminal and return `tea.ErrInterrupted` / `ErrCancelled`, then exit `130`.

---

## 6. Dual-API Component Pattern (Embeddable `tea.Model` + Standalone Wrapper)

Every interactive or animated Bricks-DS component should support **both** direct composition inside a parent Bubble Tea v2 application and ergonomic standalone use matching existing Bricks-DS APIs.

### 6.1 Interactive Blocking Components (e.g., `inputselect`)

- **`Model` (embeddable):**
  - Constructor: `NewModel(theme tokens.Theme, prompt string, options []string) Model` (or `Selector` itself implements `tea.Model` cleanly without mutex/channel state).
  - Implements `Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() tea.View`.
  - Exposes typed accessors (`Selected() string`, `Done() bool`, `Cancelled() bool`, `Index() int`).
  - Does **not** assume it owns the entire screen unless run standalone; when embedded in a parent model, the parent forwards `tea.Msg` to `child.Update(msg)` and composes `child.View().Content`.
- **Standalone wrapper (`*Selector`):**
  - Preserves `New(theme tokens.Theme, prompt string, options []string) *Selector` and `Run() (string, error)`.
  - Validates preconditions (`ErrNoOptions`, `ErrNotTerminal`) before calling `tea.NewProgram`.
  - Configures `tea.WithInput(s.in)`, `tea.WithOutput(s.out)` (defaulting to `os.Stderr`), and `colorProfileOption(s.theme)`.

### 6.2 Background / Lifecycle Components (e.g., `spinner`)

- **`Model` (embeddable):**
  - Wraps `charm.land/bubbles/v2/spinner.Model` styled with `theme.Accent` (gated by `theme.IsColor`).
  - Implements `tea.Model` (`Init() tea.Cmd`, `Update(tea.Msg) (tea.Model, tea.Cmd)`, `View() tea.View`), plus `SetMessage(msg string)` / `Message() string`.
- **Standalone wrapper (`*Spinner`):**
  - Preserves `New(theme tokens.Theme, variant Variant) *Spinner`, `Start(msg string)`, and `Stop()`.
  - Guarded by `sync.Mutex` so concurrent `Start`/`Stop` and double `Start`/`Stop` calls are race-free and idempotent (`go test -race ./...`).
  - When `Start(msg)` runs a `tea.Program` in a background goroutine, pass:
    - `tea.WithOutput(s.out)` (defaulting to `os.Stderr`)
    - `tea.WithInput(nil)` (prevents the background spinner from competing for stdin or opening `/dev/tty`)
    - `tea.WithoutSignalHandler()` (Bubble Tea would swallow the signal and leave the host CLI running)
    - On a terminal, catch `SIGINT`/`SIGTERM` separately, let the program restore the cursor, then send the signal to the process again so the host CLI still terminates or runs its own handler. Hosts can opt out with `WithoutSignalHandler()`.
    - `colorProfileOption(s.theme)`
  - `Stop()` triggers `p.Quit()`, waits for the `Run()` goroutine to finish (`<-done`), and ensures the line is cleanly cleared.
  - Fallback / non-TTY behavior: if `s.out` is not a TTY or `tea.WithoutRenderer()` is used, ensure `Stop()` still cleans up cleanly without hanging or leaking goroutines.

---

## 7. Testing Patterns for Bubble Tea v2 Models

Prefer **two complementary layers** of tests (neither requires a real PTY):

### 7.1 Direct Elm-Architecture Unit Tests (Fast, Deterministic)

Test `Init()`, `Update(...)`, and `View()` directly on the model:

```go
m := inputselect.NewModel(tokens.MonochromeTheme(), "Pick:", []string{"A", "B"})

// Navigate down
updated, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyDown})
m = updated.(inputselect.Model)
if cmd != nil {
	t.Fatalf("unexpected cmd on navigation: %v", cmd)
}

// Confirm selection
updated, cmd = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
m = updated.(inputselect.Model)
if m.Selected() != "B" {
	t.Fatalf("got %q, want %q", m.Selected(), "B")
}
if cmd == nil {
	t.Fatal("expected a command")
}
testutil.AssertMsg(t, cmd, inputselect.DoneMsg{Index: 1, Value: "B"})

// Verify View().Content has no ANSI color codes in MonochromeTheme
view := m.View()
if strings.Contains(view.Content, "\x1b[") {
	t.Fatalf("unexpected ANSI escape in monochrome view: %q", view.Content)
}
```

### 7.2 End-to-End `tea.Program` Tests (`internal/testutil`)

When testing the full `tea.Program` lifecycle (input parsing, rendering, quit/cancellation):

```go
var in, out bytes.Buffer
in.Write([]byte("\x1b[B\r")) // Down arrow, then Enter

ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
defer cancel()

p := tea.NewProgram(
	m,
	tea.WithContext(ctx),
	tea.WithInput(&in),
	tea.WithOutput(&out),
	tea.WithWindowSize(80, 24),
	tea.WithColorProfile(colorprofile.ASCII),
	tea.WithoutSignals(),
)
finalModel, err := p.Run()
```

Notes for `internal/testutil/tui.go` migration in Wave 2:
- Always pass `tea.WithContext(ctx)` (with a bounded timeout), `tea.WithInput(...)`, `tea.WithOutput(...)`, `tea.WithWindowSize(w, h)`, and `tea.WithoutSignals()` in tests.
- Use `tea.WithColorProfile(colorprofile.ASCII)` when asserting plain-text output, or `tea.WithoutRenderer()` when testing non-rendering lifecycle behavior.
- Remove legacy `term.MakeRaw` / `term.Restore` mock hooks (`MockMakeRaw`, `MockRestoreRaw`) once `inputselect` migrates to `tea.Program`, as Bubble Tea v2 manages raw mode internally when input is a TTY and skips raw mode automatically when input is a `bytes.Buffer` or `nil`.

---

## 8. `tui-audit` Compliance Checklist

Every Wave 2 and Wave 3 file under `pkg/`, `cmd/`, and `internal/` must pass:

```bash
go test -race ./...
go vet ./...
go run ./.agent/skills/tui-audit/scripts
```

Specifically, `.agent/skills/tui-audit/scripts/audit.go` enforces on all non-`_test.go` Go files:
1. **Zero `CRITICAL` violations:** No hardcoded `\x1b`, `\033`, `\u001b`, or raw `0x1b` bytes outside `pkg/tokens/` and `internal/ansi/`. Always style via `lipgloss/v2` + `tokens.Theme`, and rely on Bubble Tea's `tea.View` / `tea.Cursor` rather than raw escape strings.
2. **Zero `WARNING` violations:** No `fmt.Print`, `fmt.Printf`, or `fmt.Println` anywhere in `pkg/`, `cmd/`, or `internal/` (not even in `examples/main.go`). Always write UI output to `os.Stderr` (`fmt.Fprint*`, `pkg/output.Manager.PrintUI`, or `tea.WithOutput(os.Stderr)`).
