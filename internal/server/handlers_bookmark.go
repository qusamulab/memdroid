package server

import (
	"net/http"

	"memdroid/internal/app"
)

func (h *handler) bookmarkList(*http.Request) (any, error) {
	bl := h.state.GetBookmarks()
	entries := bl.Entries()
	// Bookmarks are visible while detached, with unknown values.
	target, _ := h.state.Capture()
	vals := bl.Values(target.Driver, target.PID)

	type entry struct {
		Index int     `json:"index"`
		Addr  hexAddr `json:"addr"`
		Label string  `json:"label"`
		Type  string  `json:"type"`
		Value string  `json:"value"`
	}
	out := make([]entry, len(entries))
	for i, b := range entries {
		out[i] = entry{
			Index: i,
			Addr:  hexAddr(b.Addr),
			Label: b.Label,
			Type:  b.VType.String(),
			Value: vals[b.Addr],
		}
	}
	return out, nil
}

func (h *handler) bookmarkAdd(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Addr  string `json:"addr"`
		Label string `json:"label"`
	}](r)
	if err != nil {
		return nil, err
	}
	addr, err := parseAddr(req.Addr)
	if err != nil {
		return nil, err
	}
	h.state.GetBookmarks().Add(addr, req.Label, h.state.GetValueType())
	return success(fields{"addr": hexAddr(addr)}), nil
}

func (h *handler) bookmarkRemove(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Index int `json:"index"`
	}](r)
	if err != nil {
		return nil, err
	}
	if err := h.state.GetBookmarks().Remove(req.Index); err != nil {
		return nil, badRequest(err)
	}
	return success(nil), nil
}

func (h *handler) bookmarkModifyAll(r *http.Request, target app.Target) (any, error) {
	req, err := decodeJSON[struct {
		Value string `json:"value"`
	}](r)
	if err != nil {
		return nil, err
	}
	val, err := parseValue(req.Value, target.ValueType)
	if err != nil {
		return nil, err
	}
	count := h.state.GetBookmarks().ModifyAll(target.Driver, target.PID, val, target.ValueType)
	return success(fields{"count": count}), nil
}

func (h *handler) importCT(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Path string `json:"path"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Path == "" {
		return nil, badRequestf("path required")
	}
	path, err := h.resolvePath(req.Path, "")
	if err != nil {
		return nil, err
	}
	count, err := h.state.GetBookmarks().ImportCT(path)
	if err != nil {
		return nil, failed("import CT", err)
	}
	return success(fields{"imported": count}), nil
}
