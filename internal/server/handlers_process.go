package server

import (
	"net/http"

	"memdroid/internal/driver"
)

// processEntry is the wire shape for a process, shared by list and search.
type processEntry struct {
	PID  int    `json:"pid"`
	Name string `json:"name"`
}

func processEntries(procs []driver.ProcessInfo) []processEntry {
	out := make([]processEntry, len(procs))
	for i, p := range procs {
		out[i] = processEntry{PID: p.PID, Name: p.Name}
	}
	return out
}

func (h *handler) processList(w http.ResponseWriter, _ *http.Request) {
	procs, err := h.state.GetDriver().ListProcesses()
	if err != nil {
		serverError(w, "list processes", err)
		return
	}
	writeJSON(w, processEntries(procs))
}

func (h *handler) processSearch(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		Name string `json:"name"`
	}](w, r)
	if !ok {
		return
	}
	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "name required")
		return
	}
	matches, err := h.state.FindProcessByName(req.Name)
	if err != nil {
		serverError(w, "search processes", err)
		return
	}
	writeJSON(w, processEntries(matches))
}

func (h *handler) processAttach(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		PID  int    `json:"pid"`
		Name string `json:"name"`
	}](w, r)
	if !ok {
		return
	}
	if req.PID <= 0 {
		writeError(w, http.StatusBadRequest, "invalid pid")
		return
	}
	if err := h.state.Attach(req.PID, req.Name); err != nil {
		serverError(w, "attach", err)
		return
	}
	writeOK(w, map[string]any{"pid": req.PID})
}

func (h *handler) processDetach(w http.ResponseWriter, _ *http.Request) {
	if _, ok := h.requirePID(w); !ok {
		return
	}
	detached, next, err := h.state.Detach()
	if err != nil {
		serverError(w, "detach", err)
		return
	}
	out := map[string]any{"detached": detached}
	if next.PID != 0 {
		out["active_pid"] = next.PID
		out["active_name"] = next.Name
	}
	writeOK(w, out)
}

func (h *handler) processAttached(w http.ResponseWriter, _ *http.Request) {
	procs := h.state.ListAttached()
	active := h.state.GetPID()
	type entry struct {
		PID    int    `json:"pid"`
		Name   string `json:"name"`
		Active bool   `json:"active"`
	}
	out := make([]entry, len(procs))
	for i, p := range procs {
		out[i] = entry{PID: p.PID, Name: p.Name, Active: p.PID == active}
	}
	writeJSON(w, out)
}

// processSwitch makes an already-attached process the active one.
func (h *handler) processSwitch(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		PID int `json:"pid"`
	}](w, r)
	if !ok {
		return
	}
	if err := h.state.SwitchProcess(req.PID); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	writeOK(w, map[string]any{"pid": req.PID})
}

func (h *handler) processStop(w http.ResponseWriter, _ *http.Request) {
	target, ok := h.requireTarget(w)
	if !ok {
		return
	}
	pid := target.PID
	if err := target.Driver.Stop(pid); err != nil {
		serverError(w, "stop", err)
		return
	}
	writeOK(w, nil)
}

func (h *handler) processContinue(w http.ResponseWriter, _ *http.Request) {
	target, ok := h.requireTarget(w)
	if !ok {
		return
	}
	pid := target.PID
	if err := target.Driver.Continue(pid); err != nil {
		serverError(w, "continue", err)
		return
	}
	writeOK(w, nil)
}
