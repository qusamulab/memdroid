package app

import (
	"sync"

	"memdroid/internal/driver"
	"memdroid/internal/memory/modify"
	"memdroid/internal/memory/search"
	"memdroid/internal/memory/store"
	"memdroid/internal/memory/watch"
)

// State is the single shared mutable state of the tool.
// Both the CLI and HTTP server read/write through this struct.
type State struct {
	drv driver.Driver

	// processMu serializes attach, switch, detach, load and close across
	// CLI/API, and guards closed. It is taken before mu and may be held during
	// device I/O.
	processMu sync.Mutex
	closed    bool

	// mu guards the fields below and is never held during device I/O.
	mu        sync.RWMutex
	attached  map[int]attachment // keyed by PID
	pid       int                // active process, or 0
	target    *targetDriver
	session   *search.Session
	valueType search.ValueType // used while there is no session

	bookmarks *store.BookmarkList
	snapshots *snapshotStore

	Freezer      *modify.Freezer
	UndoStack    *modify.UndoStack
	Watcher      *watch.Watcher
	AlertWatcher *watch.AlertWatcher
}

func NewState(drv driver.Driver) *State {
	return &State{
		drv:          drv,
		valueType:    search.TypeInt32,
		bookmarks:    store.NewBookmarkList(),
		snapshots:    newSnapshotStore(maxSnapshotBytes),
		attached:     make(map[int]attachment),
		Freezer:      modify.NewFreezer(),
		UndoStack:    modify.NewUndoStack(),
		Watcher:      watch.NewWatcher(),
		AlertWatcher: watch.NewAlertWatcher(),
	}
}

// GetDriver allows process listing even when no process is attached.
func (s *State) GetDriver() driver.Driver {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.target != nil {
		return s.target
	}
	inactive := newTarget(s.drv, 0)
	inactive.lease.cancel()
	return inactive
}

// GetBookmarks returns the one list used for the lifetime of the state.
func (s *State) GetBookmarks() *store.BookmarkList { return s.bookmarks }
