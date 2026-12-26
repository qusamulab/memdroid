# Architecture

## Overview

```
./memdroid
  ├── CLI (cli.Console)              — interactive menu
  ├── HTTP server (:8080)            — Web UI + REST API + WebSocket
  └── app.State (shared, mutex)
        └── driver.Driver            — ADB backend
              ├── ListProcesses()    — adb shell ps -A
              ├── Attach/Detach()    — kill -STOP / -CONT via su
              ├── Peek/Poke()        — /proc/<pid>/mem via dd + base64
              └── ReadMaps()         — adb shell cat /proc/<pid>/maps
```

## Package Structure

```text
cmd/memdroid/
└── main.go                 # Flags, dependency wiring, startup and shutdown
internal/
├── app/
│   ├── state.go            # Shared state and subsystem construction
│   ├── process.go          # Attach/switch/detach/close and background teardown
│   ├── target.go           # Coherent operation targets
│   ├── lease.go            # Revocable, process-bound driver access
│   ├── session.go          # Session creation, value type and display status
│   ├── persistence.go      # Save/load and live-driver rebinding
│   └── snapshots.go        # Bounded region snapshot storage
├── cli/
│   ├── console.go          # Console construction, menu loop and shutdown
│   ├── command.go          # Action context and precondition guards
│   ├── menu.go             # One menu table for rendering and dispatch
│   ├── prompt.go           # Console input, choices and defaults
│   ├── output.go           # Terminal output and event listeners
│   ├── regions.go          # Maps, dumps and snapshot comparisons
│   ├── memory.go           # Value edits and undo
│   └── *.go                # Other actions grouped by feature
├── driver/
│   ├── driver.go           # DeviceManager and Driver interfaces
│   ├── region.go           # Memory regions and RegionFilter
│   ├── adb/                # Transport, device selection, process, maps and memory
│   └── drivertest/         # In-memory driver for device-free tests
├── server/
│   ├── server.go           # HTTP lifecycle and watch event wiring
│   ├── middleware.go       # Authentication, body limits and origin checks
│   ├── urls.go             # Listen address and browser URL helpers
│   ├── api/                # JSON endpoints under /api
│   │   ├── routes.go       # Route table and method restrictions
│   │   ├── handler.go      # Shared dependencies and route registration
│   │   ├── endpoint.go     # Endpoint types, attachment guards and error statuses
│   │   ├── request.go      # JSON decoding and shared validation
│   │   ├── response.go     # JSON responses and address formatting
│   │   ├── paths.go        # File-path confinement
│   │   └── *.go            # One resource per file, with adjacent tests
│   └── wswatch/            # Per-server WebSocket broadcast hub
├── webui/
│   ├── webui.go            # Assemble and serve embedded assets
│   ├── templates/
│   │   ├── index.html      # Page layout and navigation
│   │   └── panels/         # One template per workspace panel
│   ├── styles/             # Base, layout, components, activity, responsive
│   ├── static/js/
│   │   ├── app.js          # Startup and polling
│   │   ├── registry.js     # Action names and panel loaders
│   │   ├── core/           # Used by every panel
│   │   │   ├── actions.js  # Event delegation, availability and busy states
│   │   │   ├── api.js      # JSON transport and connection errors
│   │   │   ├── status.js   # Shared status and request coalescing
│   │   │   └── ui.js       # DOM helpers, navigation, tables and feedback
│   │   └── panels/         # One module per feature, including live events
│   └── tests/              # Browser-helper tests using Node's test runner
└── memory/
    ├── search/             # Typed, pattern and string scans; candidate filtering
    ├── pointer/            # Pointer-chain scan and resolution
    ├── inspect/            # Hex dumps, snapshots and snapshot diffs
    ├── modify/             # Writes, undo and freeze
    ├── watch/              # Change/alert polling and listener fan-out
    ├── poller/             # Keyed background goroutine manager
    └── store/              # Bookmarks, CheatEngine import and versioned JSON
```

## CLI and Application Boundaries

`cmd/memdroid/main.go` creates one ADB instance, a shared `app.State`, a
`cli.Console` and an HTTP server. It passes the server URL to the console
and waits for termination signals, CLI exit or server shutdown.

Each console has its own input buffer and output writer. Device selection and
the menu share that buffer, including any lines already read ahead. The menu
table holds each key, label and action together. Dispatch captures the target
once, before prompting. The guards in `command.go` check that same target.

Both CLI and API call `app.State.Attach`, `SwitchProcess`, `Detach`, `Save` and
`Load`. Process transitions are serialized independently of the state read
lock, keeping slow device I/O from blocking status reads. `State.Capture` returns
one PID/type/session/driver snapshot. Each attachment has a cancellable driver
lease. Transitions revoke the old lease and join I/O and background tasks.
Switching the active process also clears its undo history and region snapshots.

`State.Close` rejects new attachments and resumes every attached PID. Failed
resumes remain tracked for retry. Normal CLI exit, EOF, SIGINT and SIGTERM use
this cleanup. A loaded session must match the attached device, boot ID, PID and
process start time before either bookmarks or candidates are published.

## HTTP Endpoints

A handler in `internal/server/api` is an `endpoint`: it takes the request and returns a value or an error,
and never sees the `ResponseWriter`. `endpoint.ServeHTTP` is the only place that
turns the result into a response.

- `badRequest` and `conflict` give an error its 400 or 409 status. Any other
  error is a 500, and `failed(op, err)` names the operation that failed.
- Decoding and parsing helpers in `request.go` already return 400 errors.
- `routes.go` wraps handlers that need a process in `h.attached`, which captures
  the target once and passes it in. `h.withCandidates` also requires search
  results.

## Web UI Boundaries

At server startup, `webui.Handler` renders `templates/index.html` with its
panel templates and combines the CSS files in cascade order. The browser
still receives one HTML page at `/` and one stylesheet at `/styles.css`.
Only the JavaScript modules are served directly from `static/`. Everything
ships in one binary without a separate frontend build.

The CLI, API and value type dropdown use `search.ValueTypeNames()`.
`status.js` publishes a single status snapshot to panel loaders and controls.
`registry.js` lists the actions available to `data-click`, `data-change`,
`data-input` and `data-enter`. The event handlers in `actions.js` apply the
same availability rules to buttons and keyboard shortcuts. Dynamic row
arguments are escaped JSON data.

The setup strip links device selection, process attachment and searching.
Status controls operation availability, value types are persisted through the
API, and search results link to paginated candidates. Opening a data panel
refreshes it automatically. Search/typing operations share a busy group to
prevent overlapping session mutations. Status polling waits for each request
to finish, and the watch socket reconnects with bounded backoff.

## Dependency Graph

```
cmd/memdroid
 ├── driver/adb  → driver
 ├── app         → driver, memory/{modify,search,store,watch}
 ├── cli         → app, driver, memory/*
 └── server      → app, driver, memory/{search,watch}, server/{api,wswatch}, webui

server/api                    → app, driver, memory/*

memory/search, memory/pointer → driver
memory/inspect                → driver
memory/modify, memory/watch   → driver, memory/search, memory/poller
memory/store                  → driver, memory/search
```

## Key Design Decisions

### Driver Interfaces

`driver.DeviceManager` provides device listing, selection and Wi-Fi connections.
`driver.Driver` handles process and memory operations. Both the ADB implementation
and the in-memory test driver satisfy these interfaces. The CLI and HTTP server
share the same device manager. Name filtering lives in `app.State` and uses
the process list from the driver.

`Driver.ReadMaps` returns every writable region. Restricting a scan is a
`driver.RegionFilter` value (a kind plus optional bounds) applied by the search
package, so drivers do not implement filtering.

### ADB Memory Access

`/proc/<pid>/mem` gives direct access to a process's virtual address space.
ADB transmits data as text, so raw bytes are wrapped in base64:

```
Peek: su -c 'dd if=/proc/<pid>/mem ... | base64'  → base64.Decode()
Poke: echo <base64> | base64 -d | dd of=/proc/<pid>/mem ...
```

Attach/Detach use `kill -STOP` / `kill -CONT` because ptrace is not available
from the host side over ADB.

### Shared State (app.State)

`app.State` holds the single source of truth protected by `sync.RWMutex`.
Both the CLI goroutine and all HTTP handler goroutines read/write through it.

```
State.GetDriver()     → revocable driver for the active target
State.GetSession()    → current search session (nil if not attached)
State.GetPID()        → attached PID (0 if none)
State.Status()        → PID, type, candidate count and truncation for display
State.Attach(pid, n)  → attach, activate and create a fresh session
State.SwitchProcess(p)→ validate and activate an attached process
State.Detach()        → unfreeze/unwatch, detach, promote the next process
State.Save/Load(path) → persist and validate against the live process identity
State.Capture()       → coherent PID/type/session/driver snapshot
State.Close()         → cancel work and resume every attached process
```

`State.Status()` reads the PID and session summary together without creating
a session. `State.Capture()` supplies a live operation target and creates the
session if a bookmark-only load cleared it. The process name and identity
share one entry per PID. Only lifecycle operations change the active PID.

### Value Type Ownership

The active value type has exactly one owner at a time. Before a session exists,
`State` holds it; once a session exists, the **session** owns it and
`State.GetValueType()` delegates. `State.SetValueType` propagates into the live
session, and `Session.SetType` discards existing candidates because they were
recorded at a different byte width.

This matters because a scan and the formatting of its results must agree on the
width. Storing the type in two places let them disagree: setting the type over
the API updated `State` while the session kept scanning at the old width.

Each type is one entry in the `valueCodecs` table in `search/valuetype.go`, holding
its name, width, parsing, formatting and comparison. State files store the
type's number, so new types are appended to the end.

### Search Session

In `internal/memory/search`, `session.go` owns the session fields and summary,
`operation.go` handles cancellation and revision checks, and `candidates.go`
provides snapshots and sorted pages. `Export` and `Restore` convert a session to
and from the `Saved` fields written by `memory/store`. Each search entry point lives with its
matching implementation in `search.go`, `pattern.go` or `string.go`. They share
the scan engine in `scan.go`. `filter.go` narrows candidates using the bounded
reads in `window.go`.

`Session` holds `map[uintptr][]byte` (address → last-seen value bytes). All
fields are unexported and mutex-guarded; long scans do their I/O without
holding the lock. Only one scan/filter mutates a session at a time; finished
results are published only if the captured revision remains current. Reset,
type changes, restored sessions and process transitions invalidate old results.

```
Session.Search(target, type, filter) → scan matching regions, replace candidates
Session.SearchPattern/SearchString   → byte pattern or text, stored as bytes
Session.Filter(mode, ...)            → re-read each candidate, drop non-matching
Session.Page(offset, limit)          → one sorted page, without copying the rest
Session.Snapshot()                   → deep copy for concurrent reads
Session.Reset()                      → clear all candidates
```

`Page` exists so the API can serve `/api/search/candidates` without deep-copying
the entire candidate map on every request.

### Pointer Scan Algorithm

1. Read all rw memory regions via ReadMaps
2. Scan every pointer-aligned 8-byte value in every region → build `ptrMap[value] = []srcAddr`
3. Walk backwards from `targetAddr` up to `maxDepth` levels:
   - For each delta in `[0, maxOffset]` (step 8), look up `ptrMap[targetAddr - delta]`
   - For each source address found, check if it lies in a static region (named .so / module)
   - If yes, record the chain; if not, recurse deeper
4. Return all found chains as `[]Chain{BaseAddr, BaseLabel, Offsets, FinalAddr}`

### Watch Event Fan-out

`Watcher` and `AlertWatcher` expose `OnChange` / `OnAlert` as **registrations**
that return an unsubscribe func, backed by the generic `listeners[T]` registry:

```go
remove := state.Watcher.OnChange(func(ev watch.ChangeEvent) { ... })
```

Watch events have two consumers — the CLI prints them, and the server forwards
them to `wswatch.Hub` for the browser — and they are wired up from different
goroutines at startup. A single assignable callback field let whichever side
registered last silently win (the server's registration clobbered the CLI's),
and was raced on by the polling goroutines that invoked it.

`wswatch.Hub` is a value rather than package state, so a test — or a second
server — gets its own client set.

Both watchers poll through `valuePoller` in `watch/poll.go`. It reads the
baseline before the task starts, then passes each previous and current value to
the watcher, which decides whether to emit an event.

### Freeze / Watch Goroutines

Each task inherits the attachment context and owns a cancellation function
and completion channel. Stop/StopAll cancel tasks, then wait outside the pool
lock for workers to exit. Registrations during StopAll are rejected. Periodic
I/O checks cancellation after acquiring its semaphore and binds ADB subprocesses
to the task context. Each pool caps tasks at 128 and simultaneous I/O at eight.

Detach and exit cancel attachment access before stopping workers, so a late
registration cannot survive the transition. ADB commands also have a 30-second
timeout. The ADB manager rejects device changes while any PID is attached;
operation bindings retain their original serial.

### The Shared Scan Engine

Value, byte-sequence, pattern and string scans all run through one function,
`search.scanRegions` in `scan.go`. It reads each region via `ReadRegion` — one `adb shell`
round-trip per 32 MiB rather than one per address — fans regions out across
`scanWorkers` goroutines, and merges the per-worker match maps at the end.

A full scan issues ~50 round-trips (one per rw region) instead of millions,
bringing scan time from hours to seconds.

Two details the engine handles so callers don't have to:

- **Chunking.** A region larger than `scanChunkBytes` (32 MiB) is read in
  pieces that overlap by `width-1` bytes, so a match straddling a chunk
  boundary is still found. Without the cap, one multi-gigabyte mapping times
  `scanWorkers` would exhaust RAM.
- **Alignment.** Fixed-width types are scanned on their natural alignment (as
  Cheat Engine does); `bytes` uses stride 1. The stride offset is computed from
  the *region* base, not the chunk base, so chunking cannot shift which offsets
  a scan visits.

`Filter` sorts candidates into their regions, reads at most a 32 MiB window
at a time, and releases old windows as it advances. A single candidate in a
multi-gigabyte mapping no longer allocates the whole mapping. Failed bulk reads
fall back to `Peek` for the affected candidates.

Value scans retain at most 100,000 candidates within a 16 MiB payload budget,
plus one overflow probe. Limit reservations happen before cloning each match.
Search and filter responses expose `truncated`; filtering an incomplete set
preserves that flag. Freeze-all rejects sets above the 128-task limit.

### Pattern & String Search

`Session.SearchPattern` (byte pattern with `??` wildcards) runs on the same
engine, and `Session.SearchString` compiles a UTF-8 or UTF-16LE string into a wildcard-free pattern.

Both cap results at `PatternMaxResults` and report `Truncated` rather than
silently returning a prefix. Results carry the matched **bytes** alongside each
address, so they become the session's candidates without re-reading every hit.

## Testing

`internal/driver/drivertest` provides an in-memory `driver.Driver`. Everything
above the driver layer is pure logic over a byte-addressed process, so search,
filter, pointer scanning and the HTTP handlers are all tested without an
Android device or an `adb` binary:

```go
f := drivertest.New(drivertest.Region{Start: 0x1000, Name: "[heap]", Data: data})
st := app.NewState(f)
```

The fake records `Peeks` / `Pokes` / `RegionReads`, so a test can assert that a
change actually reduced transport round-trips. CI runs `go test -race`; the
scan engine, the poller pool and `app.State` are all concurrent, which is the
point of that flag.

## API Reference

See [docs/api.md](api.md) for the full REST + WebSocket endpoint list.

## Design Review

See [the review and resolution record](design-review.md) for the seven lifecycle
and resource-control issues addressed by these boundaries and their regression
coverage.
