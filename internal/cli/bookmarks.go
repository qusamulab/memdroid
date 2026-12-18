package cli

import "strconv"

func bookmarkList(c *cmd) {
	bl := c.st.GetBookmarks()
	if bl.Len() == 0 {
		c.println("No bookmarks")
		return
	}
	vals := bl.Values(c.Driver, c.PID)
	for i, b := range bl.Entries() {
		c.printf("[%d] 0x%x  %-20s  %s = %s\n", i, b.Addr, b.Label, b.VType, vals[b.Addr])
	}
}

func importCT(c *cmd) {
	path := c.prompt("CT file path: ")
	if path == "" {
		c.println("Path required")
		return
	}
	count, err := c.st.GetBookmarks().ImportCT(path)
	if err != nil {
		c.printf("Import failed: %v\n", err)
		return
	}
	c.printf("Imported %d bookmarks from %s\n", count, path)
}

func addBookmark(c *cmd) {
	addr, ok := c.parseAddr("Address (hex): ")
	if !ok {
		return
	}
	c.st.GetBookmarks().Add(addr, c.prompt("Label: "), c.ValueType)
	c.printf("Bookmarked 0x%x\n", addr)
}

func modifyAllBookmarks(c *cmd) {
	val, ok := c.parseValue("Value: ")
	if !ok {
		return
	}
	count := c.st.GetBookmarks().ModifyAll(c.Driver, c.PID, val, c.ValueType)
	c.printf("Modified %d bookmarks\n", count)
}

func removeBookmark(c *cmd) {
	bookmarkList(c)
	idx, err := strconv.Atoi(c.prompt("Index to remove: "))
	if err != nil {
		c.println("Invalid index")
		return
	}
	if err := c.st.GetBookmarks().Remove(idx); err != nil {
		c.printf("Remove: %v\n", err)
	}
}
