package server

import (
	"net/http"
	"strings"
	"testing"
)

func TestDeviceRequestValidation(t *testing.T) {
	e := newEnv(t, Config{})

	tests := []struct {
		name    string
		path    string
		body    string
		wantSub string
	}{
		{"device select without serial", "/api/device/select", `{}`, "serial required"},
		{"device select with empty serial", "/api/device/select", `{"serial":""}`, "serial required"},
		{"device select with invalid JSON", "/api/device/select", `{`, "invalid JSON body"},
		{"connect wifi without addr", "/api/device/connect-wifi", `{}`, "addr required"},
		{"disconnect wifi without addr", "/api/device/disconnect-wifi", `{}`, "addr required"},
		{"process search without name", "/api/process/search", `{}`, "name required"},
		{"process search with invalid JSON", "/api/process/search", `nope`, "invalid JSON body"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			msg := e.errMsg(http.MethodPost, tc.path, tc.body, http.StatusBadRequest)
			if !strings.Contains(msg, tc.wantSub) {
				t.Errorf("error = %q, want it to contain %q", msg, tc.wantSub)
			}
		})
	}
}

func TestDeviceSelectionAndStatusShareDriver(t *testing.T) {
	e := newEnv(t, Config{})
	devices := e.arr(http.MethodGet, "/api/device/list", "", http.StatusOK)
	if len(devices) != 1 || str(t, object(t, devices[0]), "serial") != "fake-device" {
		t.Fatalf("device list = %v", devices)
	}
	e.obj(http.MethodPost, "/api/device/select", `{"serial":"fake-device"}`, http.StatusOK)
	got := e.obj(http.MethodGet, "/api/status", "", http.StatusOK)
	if str(t, got, "device") != "fake-device" || e.fake.DeviceSerial() != "fake-device" {
		t.Fatalf("selection not reflected in status: %v", got)
	}
}
