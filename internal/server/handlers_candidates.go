package server

import (
	"net/http"

	"memdroid/internal/memory/search"
)

const defaultPageSize = 100

func (h *handler) searchCandidates(w http.ResponseWriter, r *http.Request) {
	pageSize := min(queryInt(r, "page_size", defaultPageSize, 1), 1000)
	page := queryInt(r, "page", 0, 0)

	sess := h.state.GetSession()
	if sess == nil {
		writeJSON(w, map[string]any{"total": 0, "page": page, "page_size": pageSize, "items": []any{}})
		return
	}

	// Format each page with the type from the same session revision.
	candidates, total, vt := sess.TypedPage(page*pageSize, pageSize)

	type entry struct {
		Addr  hexAddr `json:"addr"`
		Value string  `json:"value"`
	}
	items := make([]entry, len(candidates))
	for i, c := range candidates {
		items[i] = entry{Addr: hexAddr(c.Addr), Value: search.FormatValue(c.Value, vt)}
	}

	writeJSON(w, map[string]any{
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"items":     items,
	})
}

func (h *handler) searchTypes(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, map[string]any{
		"types":   search.ValueTypeNames(),
		"current": h.state.GetValueType().String(),
	})
}

func (h *handler) searchSetType(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		Type string `json:"type"`
	}](w, r)
	if !ok {
		return
	}
	if req.Type == "" {
		writeError(w, http.StatusBadRequest, "type required")
		return
	}
	vt, err := search.ParseValueType(req.Type)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	h.state.SetValueType(vt)
	writeOK(w, map[string]any{"value_type": vt.String()})
}
