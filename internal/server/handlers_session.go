package server

import (
	"net/http"

	"memdroid/internal/memory/store"
)

func (h *handler) sessionSave(r *http.Request) (any, error) {
	path, err := h.sessionPath(r)
	if err != nil {
		return nil, err
	}
	if err := h.state.Save(path); err != nil {
		return nil, failed("save state", err)
	}
	return success(fields{"path": path}), nil
}

func (h *handler) sessionLoad(r *http.Request) (any, error) {
	path, err := h.sessionPath(r)
	if err != nil {
		return nil, err
	}
	candidates, err := h.state.Load(path)
	if err != nil {
		return nil, failed("load state", err)
	}
	return success(fields{"path": path, "candidates": candidates}), nil
}

// Session paths are optional. An empty body also selects the default file.
func (h *handler) sessionPath(r *http.Request) (string, error) {
	req, err := decodeOptionalJSON[struct {
		Path string `json:"path"`
	}](r)
	if err != nil {
		return "", err
	}
	return h.resolvePath(req.Path, store.DefaultStateFile)
}
