package cli

import "strconv"

func (c *cmd) doAttach(pid int, name string) {
	if err := c.st.Attach(pid, name); err != nil {
		c.printf("Attach failed: %v\n", err)
		return
	}
	if name != "" {
		c.printf("Attached to %s (PID %d)\n", name, pid)
	} else {
		c.printf("Attached to PID %d\n", pid)
	}
}

func attach(c *cmd) {
	pid, err := strconv.Atoi(c.prompt("PID: "))
	if err != nil {
		c.println("Invalid PID")
		return
	}
	c.doAttach(pid, "")
}

func attachByName(c *cmd) {
	name := c.prompt("Process name (partial match): ")
	matches, err := c.st.FindProcessByName(name)
	if err != nil {
		c.printf("Search failed: %v\n", err)
		return
	}
	if len(matches) == 0 {
		c.println("No matching process found")
		return
	}
	if len(matches) == 1 {
		c.doAttach(matches[0].PID, matches[0].Name)
		return
	}
	for i, p := range matches {
		c.printf("  %d. [%d] %s\n", i+1, p.PID, p.Name)
	}
	idx, ok := c.choose("Select: ", len(matches))
	if !ok {
		return
	}
	c.doAttach(matches[idx].PID, matches[idx].Name)
}

func detach(c *cmd) {
	detached, next, err := c.st.Detach()
	if err != nil {
		c.printf("Detach failed: %v\n", err)
		return
	}
	c.printf("Detached from PID %d\n", detached)
	if next.PID != 0 {
		c.printf("Switched to PID %d (%s)\n", next.PID, next.Name)
	}
}

func switchProcess(c *cmd) {
	procs := c.st.ListAttached()
	if len(procs) == 0 {
		c.println("No attached processes")
		return
	}
	current := c.st.GetPID()
	c.println("Attached processes:")
	for i, p := range procs {
		c.printf("  %s%d. [%d] %s\n", activeMarker(p.PID, current), i+1, p.PID, processName(p.Name))
	}
	idx, ok := c.choose("Switch to: ", len(procs))
	if !ok {
		return
	}
	selected := procs[idx]
	if err := c.st.SwitchProcess(selected.PID); err != nil {
		c.printf("Switch failed: %v\n", err)
		return
	}
	c.printf("Active process: PID %d (%s)\n", selected.PID, processName(selected.Name))
}

func listAttached(c *cmd) {
	procs := c.st.ListAttached()
	if len(procs) == 0 {
		c.println("No attached processes")
		return
	}
	current := c.st.GetPID()
	for _, p := range procs {
		c.printf("  %s[%d] %s\n", activeMarker(p.PID, current), p.PID, processName(p.Name))
	}
}

// activeMarker flags the currently active process in a listing.
func activeMarker(pid, active int) string {
	if pid == active {
		return "* "
	}
	return "  "
}

// processName renders an unknown process name as a placeholder. A PID attached
// by number has no name recorded.
func processName(name string) string {
	if name == "" {
		return "(unknown)"
	}
	return name
}

func listProcesses(c *cmd) {
	procs, err := c.st.GetDriver().ListProcesses()
	if err != nil {
		c.printf("List failed: %v\n", err)
		return
	}
	for _, p := range procs {
		c.printf("PID: %5d  Name: %s\n", p.PID, p.Name)
	}
}
