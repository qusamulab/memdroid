// Package poller manages bounded, cancellable background tasks.
package poller

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"
)

const (
	// MaxTasks bounds the registered tasks per pool.
	MaxTasks = 128
	// maxConcurrentIO bounds the ticks a pool runs at once.
	maxConcurrentIO = 8
)

type task struct {
	cancel context.CancelFunc
	done   chan struct{} // closed once the worker has exited
}

// Pool runs background tasks keyed by memory address.
type Pool struct {
	mu       sync.Mutex
	tasks    map[uintptr]*task
	stopping int // StopAll calls in progress; new tasks are rejected meanwhile
	io       chan struct{}
}

func New() *Pool {
	return &Pool{tasks: make(map[uintptr]*task), io: make(chan struct{}, maxConcurrentIO)}
}

// Start runs a task whose context inherits the parent's lifetime. A completed
// task removes its own registration, while Stop keeps the key reserved until
// the worker exits.
func (p *Pool) Start(parent context.Context, key uintptr, run func(context.Context)) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := parent.Err(); err != nil {
		return err
	}
	if p.stopping > 0 {
		return fmt.Errorf("background tasks are stopping")
	}
	if _, ok := p.tasks[key]; ok {
		return fmt.Errorf("0x%x is already active", key)
	}
	if len(p.tasks) >= MaxTasks {
		return fmt.Errorf("background task limit (%d) reached", MaxTasks)
	}
	ctx, cancel := context.WithCancel(parent)
	t := &task{cancel: cancel, done: make(chan struct{})}
	p.tasks[key] = t
	go func() {
		defer p.finish(key, t)
		run(ctx)
	}()
	return nil
}

func (p *Pool) finish(key uintptr, t *task) {
	t.cancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.tasks, key)
	close(t.done)
}

// Stop cancels one task and waits for its worker to exit.
func (p *Pool) Stop(key uintptr) error {
	p.mu.Lock()
	t, ok := p.tasks[key]
	p.mu.Unlock()
	if !ok {
		return fmt.Errorf("0x%x is not active", key)
	}
	t.cancel()
	<-t.done
	return nil
}

// StopAll cancels every task and waits for all workers to exit.
func (p *Pool) StopAll() {
	p.mu.Lock()
	p.stopping++
	tasks := slices.Collect(maps.Values(p.tasks))
	p.mu.Unlock()

	for _, t := range tasks {
		t.cancel()
	}
	for _, t := range tasks {
		<-t.done
	}

	p.mu.Lock()
	p.stopping--
	p.mu.Unlock()
}

// List returns the active keys in ascending order.
func (p *Pool) List() []uintptr {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Sorted(maps.Keys(p.tasks))
}

// Every calls onTick at each interval until ctx is cancelled. It bounds
// simultaneous I/O and checks cancellation again after a tick or a semaphore
// wait, so cancellation cannot schedule a final unwanted write.
func (p *Pool) Every(ctx context.Context, interval time.Duration, onTick func()) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
		select {
		case <-ctx.Done():
			return
		case p.io <- struct{}{}:
		}
		if ctx.Err() == nil {
			onTick()
		}
		<-p.io
	}
}
