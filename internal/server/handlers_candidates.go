package server

import (
	"net/http"

	"memdroid/internal/memory/search"
)

const (
	defaultPageSize = 100
	maxPageSize     = 1000
)

type candidateEntry struct {
	Addr  hexAddr `json:"addr"`
	Value string  `json:"value"`
}

func (h *handler) searchCandidates(r *http.Request) (any, error) {
	pageSize := min(queryInt(r, "page_size", defaultPageSize, 1), maxPageSize)
	page := queryInt(r, "page", 0, 0)

	total, items := 0, []candidateEntry{}
	if sess := h.state.GetSession(); sess != nil {
		// Format each page with the type from the same session revision.
		candidates, count, vt := sess.Page(page*pageSize, pageSize)
		total = count
		items = convert(candidates, func(c search.Candidate) candidateEntry {
			return candidateEntry{Addr: hexAddr(c.Addr), Value: search.FormatValue(c.Value, vt)}
		})
	}
	return fields{
		"total":     total,
		"page":      page,
		"page_size": pageSize,
		"items":     items,
	}, nil
}

func (h *handler) searchTypes(*http.Request) (any, error) {
	return fields{
		"types":   search.ValueTypeNames(),
		"current": h.state.GetValueType().String(),
	}, nil
}

func (h *handler) searchSetType(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Type string `json:"type"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Type == "" {
		return nil, badRequestf("type required")
	}
	vt, err := search.ParseValueType(req.Type)
	if err != nil {
		return nil, badRequest(err)
	}
	h.state.SetValueType(vt)
	return success(fields{"value_type": vt.String()}), nil
}
