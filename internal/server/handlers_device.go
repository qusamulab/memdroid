package server

import "net/http"

func (h *handler) deviceList(*http.Request) (any, error) {
	devices, err := h.devices.ListDevices()
	if err != nil {
		return nil, failed("list devices", err)
	}
	type entry struct {
		Serial string `json:"serial"`
	}
	return convert(devices, func(serial string) entry { return entry{Serial: serial} }), nil
}

func (h *handler) deviceSelect(r *http.Request) (any, error) {
	req, err := decodeJSON[struct {
		Serial string `json:"serial"`
	}](r)
	if err != nil {
		return nil, err
	}
	if req.Serial == "" {
		return nil, badRequestf("serial required")
	}
	if err := h.devices.SelectDevice(req.Serial); err != nil {
		return nil, failed("select device", err)
	}
	return success(fields{"serial": req.Serial}), nil
}

type wifiRequest struct {
	Addr string `json:"addr"` // host:port, not a memory address
}

func (h *handler) deviceConnectWifi(r *http.Request) (any, error) {
	req, err := decodeJSON[wifiRequest](r)
	if err != nil {
		return nil, err
	}
	if req.Addr == "" {
		return nil, badRequestf("addr required (host:port)")
	}
	if err := h.devices.ConnectWifi(req.Addr); err != nil {
		return nil, failed("connect wifi", err)
	}
	return success(fields{"serial": req.Addr}), nil
}

func (h *handler) deviceDisconnectWifi(r *http.Request) (any, error) {
	req, err := decodeJSON[wifiRequest](r)
	if err != nil {
		return nil, err
	}
	if req.Addr == "" {
		return nil, badRequestf("addr required")
	}
	if err := h.devices.DisconnectWifi(req.Addr); err != nil {
		return nil, failed("disconnect wifi", err)
	}
	return success(nil), nil
}
