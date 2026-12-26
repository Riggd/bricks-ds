# Bricks-DS Project Plan & Roadmap

> Reference document for orchestration sessions (`/teamwork`, `/goal`, or multi-agent workflows).
> Current status: **v0.2.0** on `main` (Phases 1 & 2 complete).

## Ground Rules & Verification

Every phase and task must satisfy `.agent/rules/tui-standards.md` and pass:

```bash
go test -race ./...
go run ./.agent/skills/tui-audit/scripts
```

- **Stdout** is strictly for machine-readable data; **Stderr** is for all UI, prompts, and logs (`pkg/output`).
- **Color**: Support `NO_COLOR` and explicit `--no-color` / `--no-color=false` overrides; never hardcode raw ANSI color codes outside `pkg/tokens` / `internal/ansi`.
- **Exit codes**: `0` (success), `1` (general error), `130` (SIGINT/Ctrl+C with cursor restored).

---

## Phase 1: v0.1 Stabilization & In-Flight Work

### 1.1 Land Adaptive Dark/Light Mode Auto-Detection
- **Status:** Done — [PR #3](https://github.com/Riggd/bricks-ds/pull/3) (`feat/adaptive-mode-cli`) merged into `main`.
- **Scope:**
  - Review and merge PR #3 (`COLORFGBG` detection in `pkg/tokens/detect.go`, `--mode` flag in `cmd/bricks-ds`, unit tests, `README.md` updates, and Visual Verification rule in `.agent/rules/tui-standards.md`).
- **Done when:** PR #3 is merged into `main` and `go test -race ./...` passes on `main`.

### 1.2 Resolve Pre-Existing `tui-audit` Warning
- **Status:** Done — updated `pkg/components/input_select/examples/main.go` to write UI confirmation output to `os.Stderr`.
- **Scope:**
  - Fix the pre-existing `tui-audit` warning in `pkg/components/input_select/examples/main.go`.
- **Done when:** `go run ./.agent/skills/tui-audit/scripts` reports `0` critical violations and `0` warnings across the repo.

### 1.3 Complete `npm` Wrapper Binary Distribution
- **Status:** Done — implemented `npm/install.js` (GoReleaser archive download, redirect handling, SHA-256 `checksums.txt` verification, tar.gz/zip extraction), cross-platform `npm/cli.js` shim, `.goreleaser.yml`, and `npm/install.test.js` (`12/12` passing).
- **Scope:**
  - Implement the binary download logic in `npm/install.js` (currently marked `TODO: Implement binary download logic here.`).
  - Verify `npm/package.json` and release/tag binary naming align with GoReleaser or GitHub Releases.
- **Done when:** `npm/install.js` downloads/verifies the platform binary cleanly and has no remaining `TODO`s.

---

## Phase 2: v0.2 — Bubble Tea v2 Migration

> Tracked in `README.md`: *"Version 0.2 moves the components onto Bubble Tea v2."*

### 2.1 Add Bubble Tea v2 Dependency & Shared Model Conventions
- **Status:** Done — added `charm.land/bubbletea/v2` (`v2.4.1`), `charm.land/lipgloss/v2` (`v2.1.1`), and `charm.land/bubbles/v2` (`v2.2.2`) to `go.mod` (upgrading Go directive to `1.26.0`) and documented conventions in `docs/BUBBLETEA_V2_CONVENTIONS.md`.
- **Scope:**
  - Add Bubble Tea v2 (and Lip Gloss / Bubbles if needed) to `go.mod`.
  - Define standard component interface/conventions (how `tokens.Theme`, `output.Manager`, `NO_COLOR`, and `Ctrl+C` / exit code `130` integrate with Bubble Tea v2 models).
- **Done when:** Conventions are documented and `go.mod` builds cleanly.

### 2.2 Migrate Existing Components
- **Status:** Done — both components migrated to Bubble Tea v2 + Lip Gloss v2 (`tea.Model` + standalone wrappers) with passing `-race` tests and `0` `tui-audit` violations.
- **`pkg/components/input_select`**
  - Port interactive selection to Bubble Tea v2 while preserving `ErrNoOptions`, `ErrNotTerminal`, and `ErrCancelled` semantics.
  - Update `input_select_test.go` and `examples/main.go`.
- **`pkg/components/spinner`**
  - Port spinner animations to Bubble Tea v2 while preserving thread-safe usage and `Accent` token styling.
  - Update `spinner_test.go` and `examples/main.go`.
- **Done when:** Both components pass `go test -race ./...` and `tui-audit` with zero regressions.

### 2.3 Update Scaffolding Skill & Test Utilities
- **Status:** Done — added Bubble Tea v2 test helpers in `pkg/testutil/bubbletea.go` (removing legacy `MockMakeRaw`/`MockRestoreRaw` from `pkg/testutil/tui.go`) and updated `.agent/skills/create-component/` to scaffold Bubble Tea v2 components cleanly.
- **Scope:**
  - Update `.agent/skills/create-component/` templates/scripts so newly generated components use Bubble Tea v2 patterns by default.
  - Update `pkg/testutil/tui.go` helpers for testing Bubble Tea v2 models.
- **Done when:** Running `.agent/skills/create-component/scripts/create.sh` produces a passing, `tui-audit`-clean Bubble Tea v2 component.

---

## Phase 3: v1.0 Readiness

### 3.1 Expand Component Library (Optional / As Prioritized)
- **Status:** Done — added `text_input`, `confirm`, `progress`, `table`, and `badge` in `pkg/components/*`, each with Bubble Tea v2 `tea.Model` + standalone wrappers, unit tests, `examples/main.go`, and `0` `tui-audit` violations.
- Candidate components using `.agent/skills/create-component/`:
  - Text input / confirmation prompt
  - Progress bar
  - Table / status badge
- **Done when:** Each component has unit tests, an example in `examples/main.go`, and passes `tui-audit`.

### 3.2 API Freeze & Release Polish
- **Status:** Done (ready to tag `v1.0.0` on `main`) — audited public APIs across `pkg/tokens`, `pkg/components/*`, and `pkg/output` (added `Prompt()` on `confirm.Confirm` and `input_select.Selector`, and `Message()` on `spinner.Spinner`), added `CHANGELOG.md` and `CONTRIBUTING.md`, documented all components in `README.md`, and removed the alpha notice.
- **Scope:**
  - Audit public APIs across `pkg/tokens`, `pkg/components/*`, and `pkg/output` for consistency before removing the alpha notice in `README.md`.
  - Keep CI (`go test -race ./...`, `go vet ./...`, `gofmt`, `tui-audit`, and `npm` tests in `.github/workflows/ci.yml`) green on every PR.
  - Add `CHANGELOG.md` and `CONTRIBUTING.md` ahead of `v1.0.0`.
  - Tag `v1.0.0` after API freeze (`v0.2.0` already tagged).
- **Done when:** Public APIs are frozen, `CHANGELOG.md` is ready, alpha notice is removed from `README.md`, and `v1.0.0` is ready to tag.

---

## Phase 4: Public Launch (Distribution, Examples & Marketing)

### 4.1 Release Automation & `npm` Distribution
- **Status:** Done — `.github/workflows/release.yml` runs GoReleaser on `v*` tags; `npm/package.json` is configured for public scoped publishing (`version: "1.0.0"`, `publishConfig.access: "public"`); `README.md` documents `@v1.0.0` and `npx @riggd/bricks-ds`; and `CONTRIBUTING.md` documents the `npm publish` release flow.
- **Scope:**
  - Add `.github/workflows/release.yml` to run GoReleaser (`.goreleaser.yml`) on `v*` tags and publish platform archives plus `checksums.txt` to GitHub Releases.
  - Prepare `npm/package.json` for public distribution: remove `"private": true`, align `"version"` with release tags (matching `npm/install.js`), and automate or document `npm publish`.
  - Update `README.md` installation instructions to use versioned Go tags (`@v1.0.0`) and `npx @riggd/bricks-ds`.
- **Done when:** Tagging a release automatically publishes verified GoReleaser artifacts, and `npm install` / `npx @riggd/bricks-ds` resolves and verifies the binary cleanly.

### 4.2 Showcase Examples & Visual Demos
- **Scope:**
  - Add an embedded Bubble Tea v2 composition example showing a parent `tea.Model` combining `input_select.Model` and `spinner.Model` (per `docs/BUBBLETEA_V2_CONVENTIONS.md`).
  - Upgrade `cmd/bricks-ds/main.go` into an interactive end-to-end showcase demonstrating `input_select`, `spinner`, and `pkg/output` stream separation (UI on `stderr`, pipeable data on `stdout`).
  - Refresh `docs/demo.gif` and add visual comparisons for `dark`, `light`, and `NO_COLOR` / `--no-color` modes.
- **Done when:** All new examples pass `go test -race ./...` and `go run ./.agent/skills/tui-audit/scripts` with zero violations, and updated demos are committed.

### 4.3 Marketing & Documentation Site
- **Scope:**
  - Build and deploy a lightweight static landing/docs site (e.g., GitHub Pages with Astro/Starlight or VitePress) showcasing semantic token palettes (`dark`/`light`), recorded component demos, and copy-paste Go snippets—or finalize an expanded `README.md` + `pkg.go.dev` launch page.
- **Done when:** Public documentation/landing site is live and linked from `README.md` and repository metadata.
