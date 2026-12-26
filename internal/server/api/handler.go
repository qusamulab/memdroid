// Package api implements the JSON endpoints under /api.
package api

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/driver"
)

// handler carries the shared state every endpoint needs. Endpoints themselves
// live in one file per resource, named after its path.
type handler struct {
	state   *app.State
	devices driver.DeviceManager
	// fileRoot restricts which paths session save/load and .CT import may
	// touch. Empty means unrestricted (CLI-equivalent behaviour).
	fileRoot string
}

// Register adds every API route to mux. File paths in requests are confined to
// fileRoot; an empty fileRoot disables the restriction.
func Register(mux *http.ServeMux, state *app.State, devices driver.DeviceManager, fileRoot string) {
	h := &handler{state: state, devices: devices, fileRoot: fileRoot}
	for _, rt := range h.routes() {
		mux.HandleFunc(rt.path, only(rt.method, rt.handler))
	}
}
