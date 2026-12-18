package server

import "net/http"

func (h *handler) mapsList(w http.ResponseWriter, _ *http.Request) {
	target, ok := h.requireTarget(w)
	if !ok {
		return
	}
	pid := target.PID
	regions, err := target.Driver.ReadMaps(pid)
	if err != nil {
		serverError(w, "read maps", err)
		return
	}
	type entry struct {
		Start hexAddr `json:"start"`
		End   hexAddr `json:"end"`
		Size  int     `json:"size"`
		Name  string  `json:"name"`
	}
	out := make([]entry, len(regions))
	for i, r := range regions {
		out[i] = entry{
			Start: hexAddr(r.Start),
			End:   hexAddr(r.End),
			Size:  int(r.End - r.Start),
			Name:  r.Name,
		}
	}
	writeJSON(w, out)
}
