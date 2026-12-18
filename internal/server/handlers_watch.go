package server

import (
	"net/http"

	"memdroid/internal/memory/watch"
)

func (h *handler) watchAdd(w http.ResponseWriter, r *http.Request) {
	target, ok := h.requireTarget(w)
	if !ok {
		return
	}
	pid := target.PID
	req, ok := decodeJSON[struct {
		Addr       string `json:"addr"`
		IntervalMs int    `json:"interval_ms"`
	}](w, r)
	if !ok {
		return
	}
	addr, ok := requireAddr(w, req.Addr)
	if !ok {
		return
	}
	interval, ok := requireDuration(w, req.IntervalMs, watch.DefaultPollInterval)
	if !ok {
		return
	}
	vt := target.ValueType
	if err := h.state.Watcher.Watch(target.Driver, pid, addr, vt, interval); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, map[string]any{
		"addr":        hexAddr(addr),
		"value_type":  vt.String(),
		"interval_ms": interval.Milliseconds(),
	})
}

func (h *handler) watchRemove(w http.ResponseWriter, r *http.Request) {
	removeAddress(w, r, h.state.Watcher.Unwatch)
}

func (h *handler) watchList(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, hexAddrs(h.state.Watcher.List()))
}
