// Package adb implements the driver.Driver interface over Android Debug Bridge.
// All operations run as root on the device via "adb shell su -c ...".
package adb

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"sync"
	"time"

	"memdroid/internal/driver"
)

// commandTimeout bounds a single adb invocation, including a stalled transport.
const commandTimeout = 30 * time.Second

var _ driver.Driver = (*ADB)(nil)

// ADB implements driver.Driver using the adb CLI.
//
// New returns the shared instance that selects devices and attaches processes.
// WithContext derives operation bindings from it, which only carry ctx and
// fixedSerial.
type ADB struct {
	// deviceMu serializes attach/detach with device changes and guards attached.
	deviceMu sync.Mutex
	attached map[int]struct{}

	// mu guards serial, so status reads never wait for device I/O.
	mu     sync.RWMutex
	serial string // empty = use the single connected device

	ctx         context.Context
	fixedSerial *string
}

// New returns a new ADB driver. Call SelectDevice before use when multiple
// devices are connected.
func New() *ADB {
	return &ADB{attached: make(map[int]struct{})}
}

// Context returns the lifetime of this transport binding.
func (a *ADB) Context() context.Context {
	if a.ctx != nil {
		return a.ctx
	}
	return context.Background()
}

// WithContext fixes the selected serial for the whole operation, including
// multi-command reads. Later UI selection changes cannot retarget it.
func (a *ADB) WithContext(ctx context.Context) driver.Driver {
	serial := a.DeviceSerial()
	return &ADB{ctx: ctx, fixedSerial: &serial}
}

// shell runs "adb [-s serial] shell <args...>" and returns its stdout.
func (a *ADB) shell(args ...string) ([]byte, error) {
	out, err := a.command(append(a.baseArgs("shell"), args...)...)
	if err != nil {
		return nil, execErr(fmt.Sprintf("adb shell %s", strings.Join(args, " ")), err)
	}
	return out, nil
}

// shellRoot runs a command as root: adb shell su -c '<cmd>'.
func (a *ADB) shellRoot(cmd string) ([]byte, error) {
	return a.shell("su", "-c", cmd)
}

// baseArgs prepends [-s serial] when a device is selected.
func (a *ADB) baseArgs(verb string) []string {
	if s := a.DeviceSerial(); s != "" {
		return []string{"-s", s, verb}
	}
	return []string{verb}
}

func (a *ADB) command(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(a.Context(), commandTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "adb", args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return out, err
}

// execErr enriches an exec error with the stderr output from the failed command.
func execErr(op string, err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		detail := strings.TrimSpace(string(exitErr.Stderr))
		return fmt.Errorf("%s: %s", op, detail)
	}
	return fmt.Errorf("%s: %w", op, err)
}
