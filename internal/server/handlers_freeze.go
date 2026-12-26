package server

import (
	"net/http"

	"memdroid/internal/app"
)

func (h *handler) memoryFreeze(r *http.Request, target app.Target) (any, error) {
	addr, val, err := decodeAddrValue(r, target.ValueType)
	if err != nil {
		return nil, err
	}
	if err := h.state.Freezer.Freeze(target.Driver, target.PID, addr, val); err != nil {
		return nil, badRequest(err)
	}
	return success(fields{"addr": hexAddr(addr)}), nil
}

func (h *handler) memoryFreezeAll(_ *http.Request, target app.Target) (any, error) {
	count, err := h.state.Freezer.FreezeAllCandidates(target.Driver, target.Session)
	if err != nil {
		return nil, badRequest(err)
	}
	return success(fields{"count": count}), nil
}

func (h *handler) freezeSetInterval(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		IntervalMs int `json:"interval_ms"`
	}](r)
	if err != nil {
		return nil, err
	}
	// Unlike a watch, there is no default to fall back to.
	if req.IntervalMs == 0 {
		return nil, badRequestf("interval_ms must be positive")
	}
	interval, err := parseInterval(req.IntervalMs, 0)
	if err != nil {
		return nil, err
	}
	h.state.Freezer.SetInterval(interval)
	return success(fields{"interval_ms": req.IntervalMs}), nil
}
