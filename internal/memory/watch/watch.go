package watch

import (
	"bytes"
	"time"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

// ChangeEvent is emitted when a watched value changes.
type ChangeEvent struct {
	Addr uintptr
	Prev string
	Cur  string
}

// Watcher monitors a set of addresses and notifies its listeners when a value
// changes. Listeners are invoked from watcher goroutines and must be safe for
// concurrent use.
type Watcher struct {
	values   valuePoller
	onChange listeners[ChangeEvent]
}

func NewWatcher() *Watcher {
	return &Watcher{values: newValuePoller("watch")}
}

// OnChange registers fn to receive every change event and returns a function
// that unregisters it. Multiple consumers (CLI output, WebSocket push) can
// subscribe at once.
func (w *Watcher) OnChange(fn func(ChangeEvent)) (remove func()) {
	return w.onChange.add(fn)
}

// Watch polls addr every interval and calls OnChange when the value changes.
// Returns an error if addr is already being watched, the type has no fixed
// size, or the initial read fails.
func (w *Watcher) Watch(drv driver.Driver, pid int, addr uintptr, vt search.ValueType, interval time.Duration) error {
	return w.values.start(drv, pid, addr, vt, interval, func(_ driver.Driver, prev, cur []byte) {
		if bytes.Equal(cur, prev) {
			return
		}
		w.onChange.emit(ChangeEvent{
			Addr: addr,
			Prev: search.FormatValue(prev, vt),
			Cur:  search.FormatValue(cur, vt),
		})
	})
}

// Unwatch stops watching addr.
func (w *Watcher) Unwatch(addr uintptr) error { return w.values.pool.Stop(addr) }

// UnwatchAll stops all watchers.
func (w *Watcher) UnwatchAll() { w.values.pool.StopAll() }

// List returns all currently watched addresses.
func (w *Watcher) List() []uintptr { return w.values.pool.List() }
