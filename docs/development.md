# Development Guide

## Requirements

- Go 1.26+
- Node.js 22+ to run the browser-helper tests (not needed to build or run memdroid)
- macOS, Linux, or Windows (host PC)
- [pre-commit](https://pre-commit.com/) for local hooks

## Setup

```bash
git clone https://github.com/qusamulab/memdroid.git
cd memdroid
go mod download

# Install pre-commit hooks
brew install pre-commit   # or: pip install pre-commit
pre-commit install
```

## Build

```bash
go build -o memdroid ./cmd/memdroid
```

## Pre-commit Hooks

Configured in [.pre-commit-config.yaml](https://github.com/qusamulab/memdroid/blob/main/.pre-commit-config.yaml):

| Hook           | What it does                              |
|----------------|-------------------------------------------|
| `go-fmt`       | Formats all `.go` files with `gofmt`      |
| `go-vet`       | Runs `go vet ./...`                       |
| `go-imports`   | Cleans up import blocks with `goimports`  |
| `golangci-lint`| Runs linters defined in `.golangci.yml`   |

Run manually at any time:

```bash
pre-commit run --all-files
```

Linter config: [.golangci.yml](https://github.com/qusamulab/memdroid/blob/main/.golangci.yml)  
Enabled: `gofmt`, `goimports`, `govet`, `errcheck`, `staticcheck`

## Verification

```bash
go test -race -count=1 ./...
go vet ./...
golangci-lint run ./...
go build ./...
node --test internal/webui/tests/*.test.mjs
```

The Go tests run without an Android device or `adb`. CLI tests use
`cli.New` with a reader and writer, and HTTP tests pass one in-memory driver
to the application and server. UI tests check the rendered panels, CSS,
JavaScript imports and MIME types. Node tests check the action registry,
control requirements, API errors and escaping of dynamic arguments.

For visual checks, run `go run ./cmd/memdroid` and open the displayed URL.
Check device selection, attach, search/filter, candidate pagination, editing
and undo at desktop and narrow widths. An absent `adb` or device should display
an actionable error in the device list.

## Adding a New Feature

1. Put reusable behavior in the appropriate package:
   - `internal/app/` — operations shared by CLI and HTTP, process lifecycle
   - `internal/memory/search/` — scanning and filtering
   - `internal/memory/inspect/` — hex dumps, snapshots and diffs
   - `internal/memory/modify/` — writes, undo and freeze
   - `internal/memory/watch/` — background monitoring
   - `internal/memory/store/` — bookmarks, imports and file formats
   - `internal/driver/adb/` — ADB transport

2. Add a `func(*cmd)` action to the matching file in `internal/cli/`. Use the
   console helpers for prompts and output. Register its key and label in
   `menu.go`, using `attached` or `withSession` for commands with prerequisites.
   Use the captured target throughout the command.

3. Add HTTP handlers to `internal/server/api/<resource>.go` and register
   their paths in `routes.go`, wrapped in `h.attached` if they need a process.
   Return a value or an error; use `badRequest` for invalid input and `failed`
   for operations that did not succeed. Keep resource tests beside the handlers.

4. In `internal/webui/`, add the panel to `templates/panels/<name>.html`
   and include it in `templates/index.html` alongside its navigation button.
   Use declarative action attributes, and `report` and `renderTable` from
   `core/ui.js` for results and lists. Put the module in
   `static/js/panels/` and register its actions and panel loaders in
   `static/js/registry.js`. Edit the matching file under `styles/`. If you add a
   stylesheet, include it in the cascade order in `webui.go`. Rebuild and restart the Go server after editing embedded assets.

5. Update [Usage](usage.md), [API Reference](api.md) and
   [Architecture](architecture.md) when behavior or structure changes.

## Commit Convention

Write descriptive commit messages. Format:

```
<Package>: <short summary>

- detail 1
- detail 2
```

Example:
```
search/filter.go: add fuzzy float comparison

- Treat float32/64 values within 1e-6 as equal to handle
  floating-point drift in game engines.
```
