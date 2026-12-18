package server

import (
	"testing"
)

func TestIsLoopback(t *testing.T) {
	tests := []struct {
		addr string
		want bool
	}{
		{"127.0.0.1:8080", true},
		{"127.0.0.53:8080", true},
		{"localhost:8080", true},
		{"[::1]:8080", true},
		{"0.0.0.0:8080", false},
		{":8080", false},
		{"192.168.1.5:8080", false},
		{"[::]:8080", false},

		// Bare hosts with no port.
		{"127.0.0.1", true},
		{"localhost", true},
		{"::1", true},
		{"192.168.1.5", false},
		{"example.com", false},
		{"", false},
	}
	for _, tc := range tests {
		t.Run(tc.addr, func(t *testing.T) {
			if got := IsLoopback(tc.addr); got != tc.want {
				t.Errorf("IsLoopback(%q) = %v, want %v", tc.addr, got, tc.want)
			}
		})
	}
}

func TestDisplayURL(t *testing.T) {
	tests := []struct {
		addr string
		want string
	}{
		{"127.0.0.1:8080", "http://127.0.0.1:8080"},
		{"localhost:8080", "http://localhost:8080"},
		// IPv6 hosts must keep their brackets, or the URL is unusable.
		{"[::1]:8080", "http://[::1]:8080"},
		{"[fe80::1]:8080", "http://[fe80::1]:8080"},
		{"0.0.0.0:8080", "http://localhost:8080"},
		{"[::]:8080", "http://localhost:8080"},
		{":8080", "http://localhost:8080"},
		{"192.168.1.5:8080", "http://192.168.1.5:8080"},

		// No port at all: SplitHostPort fails and the input is passed through.
		{"localhost", "http://localhost"},
		{"example.com", "http://example.com"},
	}
	for _, tc := range tests {
		t.Run(tc.addr, func(t *testing.T) {
			if got := DisplayURL(tc.addr); got != tc.want {
				t.Errorf("DisplayURL(%q) = %q, want %q", tc.addr, got, tc.want)
			}
		})
	}
}
