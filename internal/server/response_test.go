package server

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHexAddrMarshalJSON(t *testing.T) {
	tests := []struct {
		in   hexAddr
		want string
	}{
		{0, `"0x0"`},
		{500, `"0x1f4"`},
		{0x1000, `"0x1000"`},
		{0xdeadbeef, `"0xdeadbeef"`},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			got, err := json.Marshal(tc.in)
			if err != nil {
				t.Fatalf("Marshal: %v", err)
			}
			if string(got) != tc.want {
				t.Errorf("Marshal(%d) = %s, want %s", uint64(tc.in), got, tc.want)
			}
			if tc.in.String() != strings.Trim(tc.want, `"`) {
				t.Errorf("String() = %q, want %q", tc.in.String(), strings.Trim(tc.want, `"`))
			}
		})
	}
}

func TestHexAddrMarshalsInsideStruct(t *testing.T) {
	v := struct {
		Addr hexAddr `json:"addr"`
	}{Addr: 500}
	got, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if want := `{"addr":"0x1f4"}`; string(got) != want {
		t.Errorf("Marshal = %s, want %s", got, want)
	}
}

func TestHexAddrsEmptyIsArrayNotNull(t *testing.T) {
	got, err := json.Marshal(hexAddrs(nil))
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	if string(got) != "[]" {
		t.Errorf("Marshal(hexAddrs(nil)) = %s, want []", got)
	}
}
