package cli

import "memdroid/internal/memory/watch"

func setAlert(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	c.println("Condition: above, below, changed")
	cond, err := watch.ParseAlertCondition(c.prompt("Condition: "))
	if err != nil {
		c.printf("%v\n", err)
		return
	}
	vt := c.ValueType
	cfg := watch.AlertConfig{
		Addr:      addr,
		Condition: cond,
		Action:    watch.ActionNotify,
	}
	if cond != watch.AlertChanged {
		threshold, ok := c.parseValue("Threshold value: ")
		if !ok {
			return
		}
		cfg.Threshold = threshold
	}
	action := c.prompt("Action (notify / write) [default: notify]: ")
	if action == "write" {
		cfg.Action = watch.ActionWrite
		writeVal, ok := c.parseValue("Value to write when triggered: ")
		if !ok {
			return
		}
		cfg.WriteVal = writeVal
	}
	interval, ok := c.promptInterval("Poll interval")
	if !ok {
		return
	}
	if err := c.st.AlertWatcher.WatchWithAlert(c.Driver, c.PID, vt, cfg, interval); err != nil {
		c.printf("Alert failed: %v\n", err)
		return
	}
	c.printf("Alert set on 0x%x: condition=%s action=%s\n", addr, cond, action)
}

func removeAlert(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	if err := c.st.AlertWatcher.RemoveAlert(addr); err != nil {
		c.printf("Remove alert: %v\n", err)
	} else {
		c.printf("Alert removed for 0x%x\n", addr)
	}
}
