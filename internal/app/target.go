package app

import (
	"context"
	"fmt"
	"sync"

	"memdroid/internal/driver"
)

// targetLease prevents late CLI requests and background tasks from using an
// attachment after a transition. Only transport calls hold mu, never prompts.
type targetLease struct {
	mu     sync.RWMutex
	closed bool
	pid    int
	ctx    context.Context
	cancel context.CancelFunc
}

type targetDriver struct {
	driver.Driver
	lease *targetLease
	ctx   context.Context
}

func newTarget(d driver.Driver, pid int) *targetDriver {
	ctx, cancel := context.WithCancel(context.Background())
	bound := d
	if pid > 0 {
		bound = driver.WithContext(d, ctx)
	}
	return &targetDriver{Driver: bound, lease: &targetLease{pid: pid, ctx: ctx, cancel: cancel}, ctx: ctx}
}

// revoke waits for calls in progress and rejects any made later. Cancel the
// lease first so that those calls end promptly.
func (l *targetLease) revoke() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.closed = true
}

func (d *targetDriver) Context() context.Context { return d.ctx }

func (d *targetDriver) WithContext(ctx context.Context) driver.Driver {
	return &targetDriver{Driver: driver.WithContext(d.Driver, ctx), lease: d.lease, ctx: ctx}
}

// targetCall runs fn while holding the lease open, so a transition waits for the
// call to finish and later calls fail.
func targetCall[T any](d *targetDriver, pid int, fn func() (T, error)) (T, error) {
	d.lease.mu.RLock()
	defer d.lease.mu.RUnlock()
	var zero T
	if d.lease.closed {
		return zero, context.Canceled
	}
	if pid != d.lease.pid {
		return zero, fmt.Errorf("process changed; retry the operation")
	}
	if err := d.lease.ctx.Err(); err != nil {
		return zero, err
	}
	if err := d.ctx.Err(); err != nil {
		return zero, err
	}
	return fn()
}

// targetExec is targetCall for operations that return no value.
func targetExec(d *targetDriver, pid int, fn func() error) error {
	_, err := targetCall(d, pid, func() (struct{}, error) { return struct{}{}, fn() })
	return err
}

func (d *targetDriver) Peek(pid int, addr uintptr, n int) ([]byte, error) {
	return targetCall(d, pid, func() ([]byte, error) { return d.Driver.Peek(pid, addr, n) })
}

func (d *targetDriver) ReadRegion(pid int, addr uintptr, n int) ([]byte, error) {
	return targetCall(d, pid, func() ([]byte, error) { return d.Driver.ReadRegion(pid, addr, n) })
}

func (d *targetDriver) ReadMaps(pid int) ([]driver.Region, error) {
	return targetCall(d, pid, func() ([]driver.Region, error) { return d.Driver.ReadMaps(pid) })
}

func (d *targetDriver) Poke(pid int, addr uintptr, val []byte) error {
	return targetExec(d, pid, func() error { return d.Driver.Poke(pid, addr, val) })
}

func (d *targetDriver) Stop(pid int) error {
	return targetExec(d, pid, func() error { return d.Driver.Stop(pid) })
}

func (d *targetDriver) Continue(pid int) error {
	return targetExec(d, pid, func() error { return d.Driver.Continue(pid) })
}
