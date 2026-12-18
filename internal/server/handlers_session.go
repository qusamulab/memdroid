package server

import (
	"net/http"

	"memdroid/internal/memory/store"
)

func (h *handler) sessionSave(w http.ResponseWriter, r *http.Request) {
	path, ok := h.sessionPath(w, r)
	if !ok {
		return
	}
	if err := h.state.Save(path); err != nil {
		serverError(w, "save state", err)
		return
	}
	writeOK(w, map[string]any{"path": path})
}

func (h *handler) sessionLoad(w http.ResponseWriter, r *http.Request) {
	path, ok := h.sessionPath(w, r)
	if !ok {
		return
	}
	candidates, err := h.state.Load(path)
	if err != nil {
		serverError(w, "load state", err)
		return
	}
	writeOK(w, map[string]any{"path": path, "candidates": candidates})
}

// Session paths are optional. An empty body also selects the default file.
func (h *handler) sessionPath(w http.ResponseWriter, r *http.Request) (string, bool) {
	req, ok := decodeBody[struct {
		Path string `json:"path"`
	}](w, r, true)
	if !ok {
		return "", false
	}
	return h.resolvePath(w, req.Path, store.DefaultStateFile)
}
