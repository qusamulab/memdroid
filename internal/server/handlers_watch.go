package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/memory/watch"
)

func (h *handler) watchAdd(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Addr       string `json:"addr"`
		IntervalMs int    `json:"interval_ms"`
	}](r)
	if err != nil {
		return nil, err
	}
	addr, err := parseAddr(req.Addr)
	if err != nil {
		return nil, err
	}
	interval, err := parseInterval(req.IntervalMs, watch.DefaultPollInterval)
	if err != nil {
		return nil, err
	}
	if err := h.state.Watcher.Watch(target.Driver, target.PID, addr, target.ValueType, interval); err != nil {
		return nil, badRequest(err)
	}
	return success(fields{
		"addr":        hexAddr(addr),
		"value_type":  target.ValueType.String(),
		"interval_ms": interval.Milliseconds(),
	}), nil
}
