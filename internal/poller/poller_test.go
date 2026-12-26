package poller

import (
	"context"
	"testing"
)

func waitForCancel(ctx context.Context) { <-ctx.Done() }

func TestPoolLifecycle(t *testing.T) {
	p := New()

	started := make(chan struct{})
	done := make(chan struct{})

	err := p.Start(t.Context(), 0x10, func(ctx context.Context) {
		close(started)
		<-ctx.Done()
		close(done)
	})
	if err != nil {
		t.Fatalf("Start: %v", err)
	}
	<-started

	if got := p.List(); len(got) != 1 || got[0] != 0x10 {
		t.Errorf("List = %v, want [0x10]", got)
	}

	// Starting the same key again must fail.
	if err := p.Start(t.Context(), 0x10, func(context.Context) {}); err == nil {
		t.Errorf("duplicate Start should error")
	}

	if err := p.Stop(0x10); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	<-done // task goroutine observed the stop signal
	if got := p.List(); len(got) != 0 {
		t.Errorf("List = %v after Stop, want empty", got)
	}
	if err := p.Stop(0x10); err == nil {
		t.Errorf("Stop of missing key should error")
	}
}

func TestPoolListSortedAndStopAll(t *testing.T) {
	p := New()
	for _, k := range []uintptr{0x30, 0x10, 0x20} {
		if err := p.Start(t.Context(), k, waitForCancel); err != nil {
			t.Fatalf("Start(0x%x): %v", k, err)
		}
	}
	got := p.List()
	want := []uintptr{0x10, 0x20, 0x30}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("List = %v, want %v", got, want)
		}
	}
	p.StopAll()
	if len(p.List()) != 0 {
		t.Errorf("StopAll should clear all tasks")
	}
}

func TestStopAllJoinsWorkersAndRejectsRegistration(t *testing.T) {
	p := New()
	cancelled, release := make(chan struct{}), make(chan struct{})
	if err := p.Start(t.Context(), 1, func(ctx context.Context) {
		<-ctx.Done()
		close(cancelled)
		<-release
	}); err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() { p.StopAll(); close(done) }()
	<-cancelled
	if err := p.Start(t.Context(), 2, waitForCancel); err == nil {
		t.Error("registration during StopAll succeeded")
	}
	select {
	case <-done:
		t.Error("StopAll did not join worker")
	default:
	}
	close(release)
	<-done
	if len(p.List()) != 0 {
		t.Fatal("tasks remain after join")
	}
}
func TestPoolLimitsAndCancellation(t *testing.T) {
	p := New()
	defer p.StopAll()
	for i := range MaxTasks {
		if err := p.Start(t.Context(), uintptr(i), waitForCancel); err != nil {
			t.Fatal(err)
		}
	}
	if err := p.Start(t.Context(), MaxTasks, func(context.Context) {}); err == nil {
		t.Fatal("task limit exceeded")
	}
}

func TestPoolRejectsCancelledParent(t *testing.T) {
	p := New()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := p.Start(ctx, 1, waitForCancel); err == nil {
		t.Fatal("task started for a cancelled attachment")
	}
}
