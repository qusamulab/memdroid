package server

import (
	"memdroid/internal/app"
	"memdroid/internal/driver"
)

// handler carries the shared state every endpoint needs. Endpoints themselves
// live in the handlers_*.go files, grouped by the resource they act on.
type handler struct {
	state   *app.State
	devices driver.DeviceManager
	// fileRoot restricts which paths session save/load and .CT import may
	// touch. Empty means unrestricted (CLI-equivalent behaviour).
	fileRoot string
}
