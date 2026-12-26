// Package cli implements the interactive terminal interface.
package cli

import (
	"bufio"
	"io"
	"sync"

	"memdroid/internal/app"
	"memdroid/internal/driver"
)

const exitKey = "0"

// Console owns the input buffer for device selection and subsequent commands.
type Console struct {
	st      *app.State
	devices driver.DeviceManager
	in      *bufio.Reader
	eof     bool
	outMu   sync.Mutex
	out     io.Writer
}

func New(st *app.State, devices driver.DeviceManager, in io.Reader, out io.Writer) *Console {
	return &Console{st: st, devices: devices, in: bufio.NewReader(in), out: out}
}

// Run drives the menu until exit or EOF, then releases the attached processes.
func (c *Console) Run(serverURL string) {
	unsubscribe := c.listen()
	defer unsubscribe()
	defer c.shutdown()
	for !c.eof {
		c.printMenu(serverURL)
		choice := c.prompt("")
		if c.eof || choice == exitKey {
			return
		}
		c.dispatch(choice)
	}
}

func (c *Console) dispatch(choice string) {
	fn, ok := actions[choice]
	if !ok {
		c.println("Invalid choice")
		return
	}
	// Commands that need a live target are guarded by the menu. The zero
	// target still permits device selection and other detached actions.
	target, _ := c.st.Capture()
	fn(&cmd{Console: c, Target: target})
}

func (c *Console) shutdown() {
	if err := c.st.Close(); err != nil {
		c.printf("Shutdown: %v\n", err)
	}
	c.println("Bye!")
}
