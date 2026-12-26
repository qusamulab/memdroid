package watch

import (
	"bytes"
	"fmt"
	"time"

	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
)

// AlertCondition defines when an alert fires.
type AlertCondition int

const (
	AlertAbove   AlertCondition = iota // value > threshold
	AlertBelow                         // value < threshold
	AlertChanged                       // any change
)

// AlertAction defines what to do when the condition is met.
type AlertAction int

const (
	ActionNotify AlertAction = iota // just notify via OnAlert
	ActionWrite                     // write a value when triggered
)

// AlertConfig configures a conditional watch.
type AlertConfig struct {
	Addr      uintptr
	Condition AlertCondition
	Threshold []byte // for Above/Below comparisons
	Action    AlertAction
	WriteVal  []byte // value to write when ActionWrite
}

// met reports whether a read that returned cur, after prev, fires the alert.
func (cfg AlertConfig) met(prev, cur []byte, vt search.ValueType) bool {
	switch cfg.Condition {
	case AlertAbove:
		return search.CompareValues(cur, cfg.Threshold, vt) > 0
	case AlertBelow:
		return search.CompareValues(cur, cfg.Threshold, vt) < 0
	case AlertChanged:
		return !bytes.Equal(cur, prev)
	}
	return false
}

// AlertEvent is emitted when an alert fires.
type AlertEvent struct {
	Addr      uintptr
	Condition string
	Value     string
	Triggered bool // whether an action was taken
}

// AlertWatcher manages conditional watches with automatic actions. Listeners
// are invoked from watcher goroutines and must be safe for concurrent use.
type AlertWatcher struct {
	values  valuePoller
	onAlert listeners[AlertEvent]
}

func NewAlertWatcher() *AlertWatcher {
	return &AlertWatcher{values: newValuePoller("alert")}
}

// OnAlert registers fn to receive every alert event and returns a function that
// unregisters it.
func (aw *AlertWatcher) OnAlert(fn func(AlertEvent)) (remove func()) {
	return aw.onAlert.add(fn)
}

// ParseAlertCondition accepts either the long name or its comparison operator.
func ParseAlertCondition(s string) (AlertCondition, error) {
	switch s {
	case "above", ">":
		return AlertAbove, nil
	case "below", "<":
		return AlertBelow, nil
	case "changed", "!=":
		return AlertChanged, nil
	}
	return 0, fmt.Errorf("unknown condition %q (use: above, below, changed)", s)
}

func (c AlertCondition) String() string {
	switch c {
	case AlertAbove:
		return "above"
	case AlertBelow:
		return "below"
	case AlertChanged:
		return "changed"
	}
	return "unknown"
}

// ParseAlertAction converts an API/CLI name to an AlertAction. The empty string
// defaults to notify-only.
func ParseAlertAction(s string) (AlertAction, error) {
	switch s {
	case "", "notify":
		return ActionNotify, nil
	case "write":
		return ActionWrite, nil
	}
	return 0, fmt.Errorf("unknown action %q (use: notify, write)", s)
}

func (a AlertAction) String() string {
	if a == ActionWrite {
		return "write"
	}
	return "notify"
}

// WatchWithAlert starts a conditional watch. When the condition fires, the
// action is executed (notify or write).
func (aw *AlertWatcher) WatchWithAlert(drv driver.Driver, pid int, vt search.ValueType, cfg AlertConfig, interval time.Duration) error {
	if size := vt.Size(); cfg.Condition != AlertChanged && len(cfg.Threshold) < size {
		return fmt.Errorf("threshold too short for %s (need %d bytes)", vt, size)
	}

	return aw.values.start(drv, pid, cfg.Addr, vt, interval, func(drv driver.Driver, prev, cur []byte) {
		if !cfg.met(prev, cur, vt) {
			return
		}
		write := cfg.Action == ActionWrite && len(cfg.WriteVal) > 0
		if write {
			_ = drv.Poke(pid, cfg.Addr, cfg.WriteVal)
		}
		aw.onAlert.emit(AlertEvent{
			Addr:      cfg.Addr,
			Condition: cfg.Condition.String(),
			Value:     search.FormatValue(cur, vt),
			Triggered: write,
		})
	})
}

// RemoveAlert stops a conditional watch.
func (aw *AlertWatcher) RemoveAlert(addr uintptr) error { return aw.values.pool.Stop(addr) }

// RemoveAll stops all alerts.
func (aw *AlertWatcher) RemoveAll() { aw.values.pool.StopAll() }

// List returns all alert addresses.
func (aw *AlertWatcher) List() []uintptr { return aw.values.pool.List() }
