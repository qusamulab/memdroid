// Package driver defines the device, process and memory access the rest of the
// application depends on.
package driver

// ProcessInfo describes a running process.
type ProcessInfo struct {
	PID  int
	Name string
}

// DeviceManager is the unbound device selector shared by the CLI and HTTP API.
// A process-bound Driver never needs to change the selected device.
type DeviceManager interface {
	ListDevices() ([]string, error)
	SelectDevice(serial string) error
	DeviceSerial() string
	ConnectWifi(addr string) error
	DisconnectWifi(addr string) error
}

// Driver is the process and memory interface used by the application.
type Driver interface {
	// Process management
	ListProcesses() ([]ProcessInfo, error)
	Attach(pid int) error
	Detach(pid int) error
	Stop(pid int) error
	Continue(pid int) error

	// Memory access
	Peek(pid int, addr uintptr, size int) ([]byte, error)
	Poke(pid int, addr uintptr, data []byte) error
	// ReadMaps returns every readable and writable region.
	ReadMaps(pid int) ([]Region, error)
	// ReadRegion reads the entire region [addr, addr+size) in a single transport
	// call. This is orders of magnitude faster than Peek per address for bulk scans.
	ReadRegion(pid int, addr uintptr, size int) ([]byte, error)
}
