package cli

import (
	"fmt"
	"time"
)

func setFreezeInterval(c *cmd) {
	s := c.prompt(fmt.Sprintf("Freeze interval [current: %v]: ", c.st.Freezer.GetInterval()))
	if s == "" {
		return
	}
	d, err := time.ParseDuration(s)
	if err != nil {
		c.println("Invalid duration (e.g. 50ms, 200ms, 1s)")
		return
	}
	if d <= 0 {
		c.println("Interval must be positive")
		return
	}
	c.st.Freezer.SetInterval(d)
	c.printf("Freeze interval set to %v\n", d)
}

func freezeAt(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	val, ok := c.parseValue("Value to freeze: ")
	if !ok {
		return
	}
	if err := c.st.Freezer.Freeze(c.Driver, c.PID, addr, val); err != nil {
		c.printf("Freeze failed: %v\n", err)
		return
	}
	c.printf("Freezing 0x%x\n", addr)
}

func freezeAllCandidates(c *cmd) {
	count, err := c.st.Freezer.FreezeAllCandidates(c.Driver, c.Session)
	if err != nil {
		c.printf("Freeze: %v\n", err)
		return
	}
	c.printf("Freezing %d addresses\n", count)
}

func unfreezeAt(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	if err := c.st.Freezer.Unfreeze(addr); err != nil {
		c.printf("Unfreeze: %v\n", err)
		return
	}
	c.printf("Unfrozen 0x%x\n", addr)
}
