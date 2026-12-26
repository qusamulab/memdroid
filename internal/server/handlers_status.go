package server

import "net/http"

func (h *handler) status(*http.Request) (any, error) {
	status := h.state.Status()
	return fields{
		"pid":        status.PID,
		"attached":   status.PID != 0,
		"value_type": status.ValueType.String(),
		"candidates": status.Candidates,
		"undo_depth": h.state.UndoStack.Depth(),
		"frozen":     hexAddrs(h.state.Freezer.List()),
		"watched":    hexAddrs(h.state.Watcher.List()),
		"alerts":     hexAddrs(h.state.AlertWatcher.List()),
		"device":     h.devices.DeviceSerial(),
	}, nil
}
