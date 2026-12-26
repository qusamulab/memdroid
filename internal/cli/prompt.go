package cli

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"memdroid/internal/memory/search"
	"memdroid/internal/memory/watch"
)

// addrLabel prompts for the address most commands act on.
const addrLabel = "Address (hex): "

// prompt reads one trimmed line. At the end of the input it returns "" and sets
// eof, which ends the menu loop.
func (c *Console) prompt(label string) string {
	c.print(label)
	s, err := c.in.ReadString('\n')
	if err != nil && len(s) == 0 {
		c.eof = true
	}
	return strings.TrimSpace(s)
}

func (c *Console) promptDefault(label, fallback string) string {
	s := c.prompt(fmt.Sprintf("%s [default: %s]: ", label, fallback))
	if s == "" {
		return fallback
	}
	return s
}

// choose maps a one-based menu selection to a slice index.
func (c *Console) choose(label string, count int) (int, bool) {
	n, err := strconv.Atoi(c.prompt(label))
	if err != nil || n < 1 || n > count {
		c.println("Invalid selection")
		return 0, false
	}
	return n - 1, true
}

// promptAddr and the helpers below report invalid input themselves and return
// ok=false, so callers only have to stop.
func (c *Console) promptAddr(label string) (uintptr, bool) {
	v, err := strconv.ParseUint(c.prompt(label), 16, 64)
	if err != nil {
		c.println("Invalid address")
		return 0, false
	}
	return uintptr(v), true
}

func (c *cmd) promptValue(label string) ([]byte, bool) {
	val, err := search.ParseValue(c.prompt(label), c.ValueType)
	if err != nil {
		c.println("Invalid value")
		return nil, false
	}
	return val, true
}

func (c *Console) promptRegion() (uintptr, int, bool) {
	addr, ok := c.promptAddr("Start address (hex): ")
	if !ok {
		return 0, 0, false
	}
	size, err := strconv.Atoi(c.prompt("Size (bytes, decimal): "))
	if err != nil || size <= 0 {
		c.println("Invalid size")
		return 0, 0, false
	}
	return addr, size, true
}

func (c *Console) promptInterval(label string) (time.Duration, bool) {
	s := c.promptDefault(label, watch.DefaultPollInterval.String())
	interval, err := time.ParseDuration(s)
	if err != nil {
		c.println("Invalid interval")
		return 0, false
	}
	return interval, true
}
