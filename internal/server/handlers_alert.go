package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/memory/watch"
)

func (h *handler) alertAdd(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Addr       string `json:"addr"`
		Condition  string `json:"condition"`
		Threshold  string `json:"threshold"`
		Action     string `json:"action"`
		WriteValue string `json:"write_value"`
		IntervalMs int    `json:"interval_ms"`
	}](r)
	if err != nil {
		return nil, err
	}
	addr, err := parseAddr(req.Addr)
	if err != nil {
		return nil, err
	}
	condition, err := watch.ParseAlertCondition(req.Condition)
	if err != nil {
		return nil, badRequest(err)
	}
	action, err := watch.ParseAlertAction(req.Action)
	if err != nil {
		return nil, badRequest(err)
	}
	interval, err := parseInterval(req.IntervalMs, watch.DefaultPollInterval)
	if err != nil {
		return nil, err
	}

	cfg := watch.AlertConfig{Addr: addr, Condition: condition, Action: action}
	if condition != watch.AlertChanged {
		if cfg.Threshold, err = parseValue(req.Threshold, target.ValueType); err != nil {
			return nil, err
		}
	}
	if action == watch.ActionWrite {
		if cfg.WriteVal, err = parseValue(req.WriteValue, target.ValueType); err != nil {
			return nil, err
		}
	}

	if err := h.state.AlertWatcher.WatchWithAlert(target.Driver, target.PID, target.ValueType, cfg, interval); err != nil {
		return nil, badRequest(err)
	}
	return success(fields{
		"addr":        hexAddr(addr),
		"condition":   condition.String(),
		"action":      action.String(),
		"interval_ms": interval.Milliseconds(),
	}), nil
}
