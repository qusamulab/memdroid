package cli

func watchAt(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	interval, ok := c.promptInterval("Interval")
	if !ok {
		return
	}
	if err := c.st.Watcher.Watch(c.Driver, c.PID, addr, c.ValueType, interval); err != nil {
		c.printf("Watch failed: %v\n", err)
		return
	}
	c.printf("Watching 0x%x (%s) every %v\n", addr, c.ValueType, interval)
}

func unwatchAt(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	if err := c.st.Watcher.Unwatch(addr); err != nil {
		c.printf("Unwatch: %v\n", err)
		return
	}
	c.printf("Stopped watching 0x%x\n", addr)
}
