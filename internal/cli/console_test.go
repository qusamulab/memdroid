package cli

import (
	"bytes"
	"strings"
	"testing"

	"memdroid/internal/app"
	"memdroid/internal/driver/drivertest"
	"memdroid/internal/memory/search"
)

func TestShutdownResumesEveryAttachedProcess(t *testing.T) {
	for _, input := range []string{"0\n", "", "0"} {
		d := drivertest.New()
		s := app.NewState(d)
		for _, pid := range []int{1, 2} {
			if err := s.Attach(pid, "app"); err != nil {
				t.Fatal(err)
			}
		}
		var out bytes.Buffer
		New(s, d, strings.NewReader(input), &out).Run("http://localhost")
		for _, pid := range []int{1, 2} {
			if d.Attached(pid) {
				t.Errorf("input %q left PID %d stopped", input, pid)
			}
		}
		if !strings.HasSuffix(out.String(), "Bye!\n") {
			t.Errorf("input %q did not finish cleanly", input)
		}
	}
}

type devices struct {
	*drivertest.Fake
	calls int
}

func (d *devices) ListDevices() ([]string, error) {
	d.calls++
	return []string{"one", "two"}, nil
}

func TestConsoleSharesInputAcrossStartupAndMenu(t *testing.T) {
	d := &devices{Fake: drivertest.New()}
	st := app.NewState(d)
	var out bytes.Buffer
	c := New(st, d, strings.NewReader("2\n6\n3\n1s\nEXAMPLE\n0\n"), &out)
	c.AutoSelectDevice()
	c.Run("http://localhost")
	if d.calls != 1 || d.DeviceSerial() != "two" {
		t.Fatalf("device list read %d times, selected %q", d.calls, d.DeviceSerial())
	}
	if st.GetValueType() != search.TypeFloat32 {
		t.Fatalf("type selection lost, got %v", st.GetValueType())
	}
	for _, want := range []string{"Device: two", "Web UI: http://localhost", "PID: 1  Type: float32", "Attached to com.example.fake (PID 1)"} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing output %q", want)
		}
	}
}

func TestConsoleGuardsBeforePrompting(t *testing.T) {
	d := drivertest.New()
	var out bytes.Buffer
	c := New(app.NewState(d), d, strings.NewReader("7r\n12\n6\ninvalid\n0\n"), &out)
	c.Run("http://localhost")
	got := out.String()
	for _, want := range []string{"No process attached", "No active search session", "Invalid type"} {
		if !strings.Contains(got, want) {
			t.Errorf("missing output %q", want)
		}
	}
	if strings.Contains(got, "Region: 1=all") || strings.Contains(got, "Invalid choice") {
		t.Error("a blocked command consumed input intended for the next action")
	}
}
