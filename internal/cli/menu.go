package cli

import (
	"fmt"

	"memdroid/internal/memory/search"
)

type menuItem struct {
	key    string
	label  string
	action action
}

type menuSection struct {
	title string
	items []menuItem
}

// menu is both the rendered menu and the dispatch table. Keeping the label and
// its behaviour on the same line means a key can never appear in one and be
// missing from the other.
var menu = []menuSection{
	{"Device", []menuItem{
		{"d", "Select ADB Device", selectDevice},
		{"dw", "Connect Wi-Fi (host:port)", connectWifi},
		{"dd", "Disconnect Wi-Fi", disconnectWifi},
	}},
	{"Process", []menuItem{
		{"1", "Process List", listProcesses},
		{"1s", "Attach by Name", attachByName},
		{"2", "Attach by PID", attach},
		{"3", "Detach", attached(detach)},
		{"3s", "Switch Active Process", switchProcess},
		{"3l", "List Attached Processes", listAttached},
		{"4", "Stop Process", attached(func(c *cmd) { c.report("Stop", c.Driver.Stop(c.PID)) })},
		{"5", "Continue Process", attached(func(c *cmd) { c.report("Continue", c.Driver.Continue(c.PID)) })},
	}},
	{"Search", []menuItem{
		{"6", "Set Value Type", setValueType},
		{"7", "Search Value", attached(searchValue)},
		{"7r", "Search Value (Region filtered)", attached(searchFiltered)},
		{"8", "Filter: Changed", withSession(filterAction(search.FilterChanged))},
		{"9", "Filter: Unchanged", withSession(filterAction(search.FilterUnchanged))},
		{"10", "Filter: Increased", withSession(filterAction(search.FilterIncreased))},
		{"11", "Filter: Decreased", withSession(filterAction(search.FilterDecreased))},
		{"12", "Filter: Specific Value", withSession(filterAction(search.FilterValue))},
		{"13", "Show Candidates", withSession(showCandidates)},
		{"14", "Reset Search", resetSearch},
	}},
	{"Pattern / String", []menuItem{
		{"p", "Byte Pattern Search", attached(searchByPattern)},
		{"s8", "String Search UTF-8", attached(searchByString(search.EncodingUTF8))},
		{"s16", "String Search UTF-16LE", attached(searchByString(search.EncodingUTF16LE))},
		{"sw", "Modify String at Address", attached(modifyStringAt)},
	}},
	{"Memory", []menuItem{
		{"15", "Modify Address", attached(modifyAt)},
		{"16", "Undo Last Modify", undoLast},
		{"17", "Freeze Address", attached(freezeAt)},
		{"17i", "Set Freeze Interval", setFreezeInterval},
		{"17a", "Freeze All Candidates", withSession(freezeAllCandidates)},
		{"18", "Unfreeze Address", unfreezeAt},
		{"19", "List Frozen", func(c *cmd) { c.printAddrList(c.st.Freezer.List(), "No frozen addresses") }},
		{"20", "Watch Address", attached(watchAt)},
		{"21", "Unwatch Address", unwatchAt},
		{"22", "List Watched", func(c *cmd) { c.printAddrList(c.st.Watcher.List(), "No watched addresses") }},
		{"22a", "Set Alert (conditional watch)", attached(setAlert)},
		{"22r", "Remove Alert", removeAlert},
		{"22l", "List Alerts", func(c *cmd) { c.printAddrList(c.st.AlertWatcher.List(), "No alerts set") }},
		{"23", "Dump Memory Region", attached(dump)},
		{"23d", "Snapshot Diff", attached(snapshotDiff)},
		{"23m", "Show Memory Maps", attached(showMaps)},
	}},
	{"Pointer", []menuItem{
		{"pt", "Pointer Scan", attached(pointerScan)},
		{"pr", "Resolve Pointer Chain", attached(pointerResolve)},
	}},
	{"Import", []menuItem{
		{"ct", "Import CheatEngine .CT file", importCT},
	}},
	{"Bookmarks", []menuItem{
		{"24", "Add Bookmark", attached(addBookmark)},
		{"25", "List Bookmarks", bookmarkList},
		{"26", "Modify All Bookmarks", attached(modifyAllBookmarks)},
		{"27", "Remove Bookmark", removeBookmark},
	}},
	{"Session", []menuItem{
		{"28", "Save State", saveSession},
		{"29", "Load State", loadSession},
	}},
}

// actions indexes menu by key for dispatch. Built once at startup, which also
// makes a duplicate key impossible to miss.
var actions = buildActions()

func buildActions() map[string]action {
	out := make(map[string]action)
	for _, section := range menu {
		for _, it := range section.items {
			if _, dup := out[it.key]; dup || it.key == exitKey {
				panic("cli: duplicate menu key " + it.key)
			}
			out[it.key] = it.action
		}
	}
	return out
}

// printMenu renders the interactive menu and status header.
func (c *Console) printMenu(serverURL string) {
	status := c.st.Status()

	c.println("\n=== memdroid ===")
	serial := c.devices.DeviceSerial()
	if serial == "" {
		serial = "(none)"
	}
	c.printf("Device: %s\n", serial)
	if status.PID != 0 {
		c.printf("PID: %d  Type: %s", status.PID, status.ValueType)
		if status.Candidates > 0 {
			c.printf("  Candidates: %d", status.Candidates)
			if status.Truncated {
				c.print(" (truncated)")
			}
		}
		if depth := c.st.UndoStack.Depth(); depth > 0 {
			c.printf("  Undo: %d", depth)
		}
		c.println()
	}
	c.printf("Web UI: %s\n", serverURL)
	for _, section := range menu {
		c.printf("--- %s ---\n", section.title)
		for _, it := range section.items {
			label := it.label
			if it.key == "6" {
				label = fmt.Sprintf("%s  (current: %s)", label, status.ValueType)
			}
			c.printf("%4s. %s\n", it.key, label)
		}
	}
	c.println("--- ---")
	c.printf("%4s. Exit\n", exitKey)
	c.print("> ")
}
