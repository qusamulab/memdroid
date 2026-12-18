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

// execErr enriches an exec error with the stderr output from the failed command.
func execErr(op string, err error) error {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) && len(exitErr.Stderr) > 0 {
		detail := strings.TrimSpace(string(exitErr.Stderr))
		return fmt.Errorf("%s: %s", op, detail)
	}
	return fmt.Errorf("%s: %w", op, err)
}

// ADB implements driver.Driver using the adb CLI.
type ADB struct {
	deviceMu    sync.Mutex
	attached    map[int]struct{}
	ctx         context.Context
	fixedSerial *string
	mu          sync.RWMutex
	serial      string // empty = use the single connected device
}

// New returns a new ADB driver. Call SelectDevice before use when multiple
// devices are connected.
func New() *ADB {
	return &ADB{attached: make(map[int]struct{})}
}

// shell runs "adb [-s serial] shell <args...>" and returns combined output.
func (a *ADB) shell(args ...string) ([]byte, error) {
	cmdArgs := a.baseArgs("shell")
	cmdArgs = append(cmdArgs, args...)
	out, err := a.command(cmdArgs...)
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
	s := a.DeviceSerial()
	if s != "" {
		return []string{"-s", s, verb}
	}
	return []string{verb}
}

// Compile-time check.
var _ driver.Driver = (*ADB)(nil)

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

func (a *ADB) command(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(a.Context(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "adb", args...)
	cmd.WaitDelay = time.Second
	out, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return out, err
}
