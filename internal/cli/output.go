package cli

import (
	"fmt"

	"memdroid/internal/memory/watch"
)

const maxRows = 50

// Background notifications and the menu share the same output writer.
func (c *Console) print(text string) {
	c.outMu.Lock()
	defer c.outMu.Unlock()
	_, _ = fmt.Fprint(c.out, text)
}

func (c *Console) println(args ...any) {
	c.print(fmt.Sprintln(args...))
}

func (c *Console) printf(format string, args ...any) {
	c.print(fmt.Sprintf(format, args...))
}

func (c *Console) report(op string, err error) {
	if err != nil {
		c.printf("%s failed: %v\n", op, err)
	}
}

func (c *Console) printAddrList(addrs []uintptr, emptyMsg string) {
	if len(addrs) == 0 {
		c.println(emptyMsg)
		return
	}
	for _, addr := range addrs {
		c.printf("  0x%x\n", addr)
	}
}

func (c *Console) listen() func() {
	removeChange := c.st.Watcher.OnChange(func(ev watch.ChangeEvent) {
		c.printf("[Watch] 0x%x: %s -> %s\n", ev.Addr, ev.Prev, ev.Cur)
	})
	removeAlert := c.st.AlertWatcher.OnAlert(func(ev watch.AlertEvent) {
		action := "notify"
		if ev.Triggered {
			action = "WRITE"
		}
		c.printf("[Alert] 0x%x: condition=%s value=%s action=%s\n", ev.Addr, ev.Condition, ev.Value, action)
	})
	return func() {
		removeChange()
		removeAlert()
	}
}
