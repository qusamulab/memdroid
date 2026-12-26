package adb

import (
	"fmt"
	"strings"

	"memdroid/internal/driver"
)

var _ driver.DeviceManager = (*ADB)(nil)

func (a *ADB) DeviceSerial() string {
	if a.fixedSerial != nil {
		return *a.fixedSerial
	}
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.serial
}

// setSerial requires deviceMu, which keeps the device fixed while attached.
func (a *ADB) setSerial(serial string) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.serial = serial
}

func (a *ADB) SelectDevice(serial string) error {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.fixedSerial != nil {
		return fmt.Errorf("cannot select devices through an operation binding")
	}
	if serial == a.DeviceSerial() {
		return nil
	}
	if len(a.attached) > 0 {
		return fmt.Errorf("detach all processes before changing devices")
	}
	a.setSerial(serial)
	return nil
}

// ConnectWifi connects to a device over TCP/IP (Wi-Fi ADB).
// addr is "host:port", e.g. "192.168.1.5:5555".
func (a *ADB) ConnectWifi(addr string) error {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.fixedSerial != nil || len(a.attached) > 0 {
		return fmt.Errorf("detach all processes before changing devices")
	}
	out, err := a.command("connect", addr)
	if err != nil {
		return execErr(fmt.Sprintf("adb connect %s", addr), err)
	}
	result := strings.TrimSpace(string(out))
	if strings.HasPrefix(result, "failed") || strings.HasPrefix(result, "error") {
		return fmt.Errorf("adb connect: %s", result)
	}
	// Auto-select the newly connected device.
	a.setSerial(addr)
	return nil
}

// DisconnectWifi disconnects a TCP/IP device.
func (a *ADB) DisconnectWifi(addr string) error {
	a.deviceMu.Lock()
	defer a.deviceMu.Unlock()
	if a.fixedSerial != nil || (len(a.attached) > 0 && a.DeviceSerial() == addr) {
		return fmt.Errorf("detach all processes before disconnecting the device")
	}
	if _, err := a.command("disconnect", addr); err != nil {
		return execErr(fmt.Sprintf("adb disconnect %s", addr), err)
	}
	if a.DeviceSerial() == addr {
		a.setSerial("")
	}
	return nil
}

// ListDevices returns the serial numbers of all connected devices/emulators.
func (a *ADB) ListDevices() ([]string, error) {
	out, err := a.command("devices")
	if err != nil {
		return nil, execErr("adb devices", err)
	}
	var serials []string
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "List of") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[1] == "device" {
			serials = append(serials, fields[0])
		}
	}
	return serials, nil
}
