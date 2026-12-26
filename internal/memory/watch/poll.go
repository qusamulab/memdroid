package watch

import (
	"bytes"
	"context"
	"fmt"
	"time"

	"memdroid/internal/driver"
	"memdroid/internal/memory/poller"
	"memdroid/internal/memory/search"
)

// DefaultPollInterval is shared by watches and alerts in both frontends.
const DefaultPollInterval = 500 * time.Millisecond

// valuePoller re-reads typed values in the background. It is the shared engine
// behind Watcher and AlertWatcher.
type valuePoller struct {
	name string // prefixes errors
	pool *poller.Pool
}

func newValuePoller(name string) valuePoller {
	return valuePoller{name: name, pool: poller.New()}
}

// start calls onRead after every successful read with the previous and current
// bytes. onRead must use the driver it is given, which is bound to the task.
//
// The baseline is read before the task starts. Seeding it on the first tick
// instead would drop any change that landed between registration and that tick.
func (p valuePoller) start(
	drv driver.Driver, pid int, addr uintptr, vt search.ValueType, interval time.Duration,
	onRead func(drv driver.Driver, prev, cur []byte),
) error {
	if interval <= 0 {
		return fmt.Errorf("interval must be positive")
	}
	size := vt.Size()
	if size == 0 {
		return fmt.Errorf("%s does not support the %s type", p.name, vt)
	}
	initial, err := drv.Peek(pid, addr, size)
	if err != nil {
		return fmt.Errorf("%s: initial read failed: %w", p.name, err)
	}

	return p.pool.Start(driver.Context(drv), addr, func(ctx context.Context) {
		bound := driver.WithContext(drv, ctx)
		prev := bytes.Clone(initial)
		p.pool.Every(ctx, interval, func() {
			cur, err := bound.Peek(pid, addr, size)
			if err != nil {
				return
			}
			onRead(bound, prev, cur)
			// Clone rather than copy: a short read at a remapped boundary
			// returns fewer bytes, and copy would leave stale trailing bytes
			// in prev, so it could never compare equal again.
			prev = bytes.Clone(cur)
		})
	})
}
