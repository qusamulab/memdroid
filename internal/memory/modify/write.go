package modify

import "memdroid/internal/driver"

// WriteString overwrites a string at addr with newStr (UTF-8 bytes).
func WriteString(drv driver.Driver, pid int, addr uintptr, newStr string) error {
	return drv.Poke(pid, addr, []byte(newStr))
}
