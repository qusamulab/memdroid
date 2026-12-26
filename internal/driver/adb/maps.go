package adb

import (
	"bufio"
	"bytes"
	"fmt"
	"strings"

	"memdroid/internal/driver"
)

// ReadMaps returns all rw memory regions for pid.
func (a *ADB) ReadMaps(pid int) ([]driver.Region, error) {
	out, err := a.shellRoot(fmt.Sprintf("cat /proc/%d/maps", pid))
	if err != nil {
		return nil, fmt.Errorf("read maps pid %d: %w", pid, err)
	}
	return parseMaps(out)
}

func parseMaps(text []byte) ([]driver.Region, error) {
	var regions []driver.Region
	scanner := bufio.NewScanner(bytes.NewReader(text))
	for scanner.Scan() {
		if r, ok := parseMapsLine(scanner.Text()); ok {
			regions = append(regions, r)
		}
	}
	return regions, scanner.Err()
}

func parseMapsLine(line string) (driver.Region, bool) {
	fields := strings.Fields(line)
	if len(fields) < 5 {
		return driver.Region{}, false
	}

	var startHex, endHex uint64
	if n, _ := fmt.Sscanf(fields[0], "%x-%x", &startHex, &endHex); n != 2 {
		return driver.Region{}, false
	}

	perms := fields[1]
	if len(perms) < 2 || perms[0] != 'r' || perms[1] != 'w' {
		return driver.Region{}, false
	}

	// The pathname column is last and may contain spaces — real Android maps
	// include entries like "[anon:dalvik-main space]" — so rejoin the tail
	// rather than taking fields[5] alone.
	name := ""
	if len(fields) >= 6 {
		name = strings.Join(fields[5:], " ")
	}
	return driver.Region{Start: uintptr(startHex), End: uintptr(endHex), Name: name}, true
}
