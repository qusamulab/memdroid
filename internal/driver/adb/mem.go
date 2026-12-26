package adb

import (
	"encoding/base64"
	"fmt"
	"strings"
)

// Peek reads size bytes from addr in /proc/<pid>/mem via a root dd, piped
// through base64 to survive adb's text transport.
func (a *ADB) Peek(pid int, addr uintptr, size int) ([]byte, error) {
	cmd := fmt.Sprintf("dd if=/proc/%d/mem bs=1 skip=%d count=%d 2>/dev/null | base64", pid, addr, size)
	out, err := a.shellRoot(cmd)
	if err != nil {
		return nil, fmt.Errorf("peek 0x%x: %w", addr, err)
	}
	decoded, err := decodeB64(out)
	if err != nil {
		return nil, fmt.Errorf("peek decode 0x%x: %w", addr, err)
	}
	if len(decoded) != size {
		return nil, fmt.Errorf("peek 0x%x: short read (wanted %d bytes, got %d — address may be at region boundary or unmapped)", addr, size, len(decoded))
	}
	return decoded, nil
}

// Poke writes data to addr in /proc/<pid>/mem via a root dd. The payload is
// transmitted as base64 and decoded on-device.
func (a *ADB) Poke(pid int, addr uintptr, data []byte) error {
	b64 := base64.StdEncoding.EncodeToString(data)
	cmd := fmt.Sprintf(
		"echo %s | base64 -d | dd of=/proc/%d/mem bs=1 seek=%d count=%d conv=notrunc 2>/dev/null",
		b64, pid, addr, len(data),
	)
	if _, err := a.shellRoot(cmd); err != nil {
		return fmt.Errorf("poke 0x%x: %w", addr, err)
	}
	return nil
}

// ReadRegion reads the entire region [addr, addr+size) with as few adb shell
// round-trips as possible. Large regions are split into maxRegionChunk-byte
// pieces so that the base64 payload stays within shell buffer limits.
func (a *ADB) ReadRegion(pid int, addr uintptr, size int) ([]byte, error) {
	const maxRegionChunk = 32 << 20 // 32 MiB per adb call
	out := make([]byte, 0, size)
	for len(out) < size {
		want := min(size-len(out), maxRegionChunk)
		chunk, err := a.readChunk(pid, addr+uintptr(len(out)), want)
		if err != nil {
			return nil, err
		}
		out = append(out, chunk...)
		if len(chunk) < want {
			break // short read — reached end of readable area
		}
	}
	return out, nil
}

// readChunk reads up to size bytes in one round-trip. Unlike Peek it uses a
// large dd block size, and a short read is not an error unless it is empty.
func (a *ADB) readChunk(pid int, addr uintptr, size int) ([]byte, error) {
	cmd := fmt.Sprintf(
		"dd if=/proc/%d/mem bs=4096 skip=%d count=%d iflag=skip_bytes,count_bytes 2>/dev/null | base64",
		pid, addr, size,
	)
	raw, err := a.shellRoot(cmd)
	if err != nil {
		return nil, fmt.Errorf("read region 0x%x+%d: %w", addr, size, err)
	}
	decoded, err := decodeB64(raw)
	if err != nil {
		return nil, fmt.Errorf("read region decode 0x%x: %w", addr, err)
	}
	if len(decoded) == 0 {
		return nil, fmt.Errorf("read region 0x%x+%d: empty output (region may be inaccessible or guard page)", addr, size)
	}
	return decoded, nil
}

func decodeB64(raw []byte) ([]byte, error) {
	return base64.StdEncoding.DecodeString(strings.TrimSpace(string(raw)))
}
