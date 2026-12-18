package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/driver"
	"memdroid/internal/memory/search"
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

// requirePID returns the attached PID, writing a 400 when nothing is attached.
func (h *handler) requirePID(w http.ResponseWriter) (int, bool) {
	pid := h.state.GetPID()
	if pid == 0 {
		writeError(w, http.StatusBadRequest, "not attached")
		return 0, false
	}
	return pid, true
}

// requireSession returns the active session, writing a 400 when there is none
// or it holds no candidates.
func (h *handler) requireSession(w http.ResponseWriter) (*search.Session, bool) {
	target, err := h.state.Capture()
	sess := target.Session
	if err != nil || sess == nil || !sess.HasCandidates() {
		writeError(w, http.StatusBadRequest, "no active search session")
		return nil, false
	}
	return sess, true
}

func (h *handler) requireTarget(w http.ResponseWriter) (app.Target, bool) {
	target, err := h.state.Capture()
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return app.Target{}, false
	}
	return target, true
}
