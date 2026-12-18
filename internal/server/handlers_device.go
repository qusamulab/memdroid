package server

import "net/http"

func (h *handler) deviceList(w http.ResponseWriter, _ *http.Request) {
	devices, err := h.devices.ListDevices()
	if err != nil {
		serverError(w, "list devices", err)
		return
	}
	type entry struct {
		Serial string `json:"serial"`
	}
	out := make([]entry, len(devices))
	for i, s := range devices {
		out[i] = entry{Serial: s}
	}
	writeJSON(w, out)
}

func (h *handler) deviceSelect(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		Serial string `json:"serial"`
	}](w, r)
	if !ok {
		return
	}
	if req.Serial == "" {
		writeError(w, http.StatusBadRequest, "serial required")
		return
	}
	if err := h.devices.SelectDevice(req.Serial); err != nil {
		serverError(w, "select device", err)
		return
	}
	writeOK(w, map[string]any{"serial": req.Serial})
}

func (h *handler) deviceConnectWifi(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		Addr string `json:"addr"`
	}](w, r)
	if !ok {
		return
	}
	if req.Addr == "" {
		writeError(w, http.StatusBadRequest, "addr required (host:port)")
		return
	}
	if err := h.devices.ConnectWifi(req.Addr); err != nil {
		serverError(w, "connect wifi", err)
		return
	}
	writeOK(w, map[string]any{"serial": req.Addr})
}

func (h *handler) deviceDisconnectWifi(w http.ResponseWriter, r *http.Request) {
	req, ok := decodeJSON[struct {
		Addr string `json:"addr"`
	}](w, r)
	if !ok {
		return
	}
	if req.Addr == "" {
		writeError(w, http.StatusBadRequest, "addr required")
		return
	}
	if err := h.devices.DisconnectWifi(req.Addr); err != nil {
		serverError(w, "disconnect wifi", err)
		return
	}
	writeOK(w, nil)
}
