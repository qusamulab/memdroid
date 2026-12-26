package server

import (
	"net/http"

	"memdroid/internal/app"
	"memdroid/internal/driver"
)

func (h *handler) mapsList(_ *http.Request, target app.Target) (any, error) {
	regions, err := target.Driver.ReadMaps(target.PID)
	if err != nil {
		return nil, failed("read maps", err)
	}
	type entry struct {
		Start hexAddr `json:"start"`
		End   hexAddr `json:"end"`
		Size  int     `json:"size"`
		Name  string  `json:"name"`
	}
	return convert(regions, func(r driver.Region) entry {
		return entry{
			Start: hexAddr(r.Start),
			End:   hexAddr(r.End),
			Size:  int(r.End - r.Start),
			Name:  r.Name,
		}
	}), nil
}
