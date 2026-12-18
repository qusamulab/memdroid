package server

import "net/http"

func (h *handler) status(w http.ResponseWriter, _ *http.Request) {
	status := h.state.Status()

	writeJSON(w, map[string]any{
		"pid":        status.PID,
		"attached":   status.PID != 0,
		"value_type": status.ValueType.String(),
		"candidates": status.Candidates,
		"undo_depth": h.state.UndoStack.Depth(),
		"frozen":     hexAddrs(h.state.Freezer.List()),
		"watched":    hexAddrs(h.state.Watcher.List()),
		"alerts":     hexAddrs(h.state.AlertWatcher.List()),
		"device":     h.devices.DeviceSerial(),
	})
}
