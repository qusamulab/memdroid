package server

import "net/http"

func (h *handler) memoryFreeze(w http.ResponseWriter, r *http.Request) {
	target, ok := h.requireTarget(w)
	if !ok {
		return
	}
	pid := target.PID
	addr, val, ok := decodeAddressValue(w, r, target.ValueType)
	if !ok {
		return
	}
	if err := h.state.Freezer.Freeze(target.Driver, pid, addr, val); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, map[string]any{"addr": hexAddr(addr)})
}

func (h *handler) freezeSetInterval(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		IntervalMs int `json:"interval_ms"`
	}](w, r)
	if !ok {
		return
	}
	if req.IntervalMs <= 0 {
		writeError(w, http.StatusBadRequest, "interval_ms must be positive")
		return
	}
	interval, ok := requireDuration(w, req.IntervalMs, 0)
	if !ok {
		return
	}
	h.state.Freezer.SetInterval(interval)
	writeOK(w, map[string]any{"interval_ms": req.IntervalMs})
}

func (h *handler) memoryFreezeAll(w http.ResponseWriter, _ *http.Request) {
	sess, ok := h.requireSession(w)
	if !ok {
		return
	}
	count, err := h.state.Freezer.FreezeAllCandidates(sess.Driver(), sess)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, map[string]any{"count": count})
}

func (h *handler) memoryUnfreeze(w http.ResponseWriter, r *http.Request) {
	removeAddress(w, r, h.state.Freezer.Unfreeze)
}

func (h *handler) memoryFrozen(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, hexAddrs(h.state.Freezer.List()))
}
