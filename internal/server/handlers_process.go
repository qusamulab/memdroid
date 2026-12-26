package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/driver"
)

// processEntry is the wire shape for a process, shared by list and search.
type processEntry struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
}

func processEntries(procs []driver.ProcessInfo) []processEntry {
	return convert(procs, func(p driver.ProcessInfo) processEntry {
		return processEntry{PID: p.PID, Name: p.Name}
	})
}

func (h *handler) processList(*http.Request) (any, error) {
	procs, err := h.state.GetDriver().ListProcesses()
	if err != nil {
		return nil, failed("list processes", err)
	}
	return processEntries(procs), nil
}

func (h *handler) processSearch(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Name string `json:"name"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Name == "" {
		return nil, badRequestf("name required")
	}
	matches, err := h.state.FindProcessByName(req.Name)
	if err != nil {
		return nil, failed("search processes", err)
	}
	return processEntries(matches), nil
}

func (h *handler) processAttach(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		PID  int    `json:"pid"`
		Name string `json:"name"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.PID <= 0 {
		return nil, badRequestf("invalid pid")
	}
	if err := h.state.Attach(req.PID, req.Name); err != nil {
		return nil, failed("attach", err)
	}
	return success(fields{"pid": req.PID}), nil
}

func (h *handler) processDetach(*http.Request) (any, error) {
	if h.state.GetPID() == 0 {
		return nil, badRequestf("not attached")
	}
	detached, next, err := h.state.Detach()
	if err != nil {
		return nil, failed("detach", err)
	}
	out := success(fields{"detached": detached})
	if next.PID != 0 {
		out["active_pid"] = next.PID
		out["active_name"] = next.Name
	}
	return out, nil
}

func (h *handler) processAttached(*http.Request) (any, error) {
	active := h.state.GetPID()
	type entry struct {
		PID    int    `json:"pid"`
		Name   string `json:"name"`
		Active bool   `json:"active"`
	}
	return convert(h.state.ListAttached(), func(p app.AttachedProcess) entry {
		return entry{PID: p.PID, Name: p.Name, Active: p.PID == active}
	}), nil
}

// processSwitch makes an already-attached process the active one.
func (h *handler) processSwitch(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		PID int `json:"pid"`
	}](r)
	if err != nil {
		return nil, err
	}
	if err := h.state.SwitchProcess(req.PID); err != nil {
		return nil, badRequest(err)
	}
	return success(fields{"pid": req.PID}), nil
}

func (h *handler) processStop(_ *http.Request, target app.Target) (any, error) {
	if err := target.Driver.Stop(target.PID); err != nil {
		return nil, failed("stop", err)
	}
	return success(nil), nil
}

func (h *handler) processContinue(_ *http.Request, target app.Target) (any, error) {
	if err := target.Driver.Continue(target.PID); err != nil {
		return nil, failed("continue", err)
	}
	return success(nil), nil
}
