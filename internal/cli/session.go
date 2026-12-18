package cli

import "memdroid/internal/memory/store"

func saveSession(c *cmd) {
	path := c.promptDefault("Save file", store.DefaultStateFile)
	if err := c.st.Save(path); err != nil {
		c.printf("Save failed: %v\n", err)
		return
	}
	c.printf("Saved to %s\n", path)
}

func loadSession(c *cmd) {
	path := c.promptDefault("Load file", store.DefaultStateFile)
	if _, err := c.st.Load(path); err != nil {
		c.printf("Load failed: %v\n", err)
		return
	}
	c.printf("Loaded from %s\n", path)
}
