package cli

import "memdroid/internal/memory/modify"

func modifyStringAt(c *cmd) {
	addr, ok := c.promptAddr(addrLabel)
	if !ok {
		return
	}
	if err := modify.WriteString(c.Driver, c.PID, addr, c.prompt("New string (UTF-8): ")); err != nil {
		c.printf("Modify failed: %v\n", err)
		return
	}
	c.println("Modified successfully")
}

func modifyAt(c *cmd) {
	addr, ok := c.promptAddr(addrLabel)
	if !ok {
		return
	}
	val, ok := c.promptValue("New value: ")
	if !ok {
		return
	}
	if err := c.st.UndoStack.WithUndo(c.Driver, c.PID, addr, val); err != nil {
		c.printf("Modify failed: %v\n", err)
		return
	}
	c.printf("Modified 0x%x (undo available, depth: %d)\n", addr, c.st.UndoStack.Depth())
}

func undoLast(c *cmd) {
	if err := c.st.UndoStack.Undo(); err != nil {
		c.printf("Undo: %v\n", err)
		return
	}
	c.printf("Undone (remaining depth: %d)\n", c.st.UndoStack.Depth())
}
