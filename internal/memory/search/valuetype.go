package search

import (
	"cmp"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// ValueType identifies the numeric type used for memory searches. The values
// are written to state files, so new types must be appended.
type ValueType int

const (
	TypeInt32 ValueType = iota
	TypeInt64
	TypeFloat32
	TypeFloat64
	TypeUint32
	TypeUint64
	TypeBytes // arbitrary byte sequence
)

// valueCodec is everything that varies between value types.
type valueCodec struct {
	name string
	size int // fixed width in bytes, or 0 when variable
	// parse returns the little-endian encoding of user input.
	parse func(string) ([]byte, error)
	// format and compare are only called with at least size bytes.
	format  func([]byte) string
	compare func(a, b []byte) int
}

// valueCodecs is the single definition of each type, in display order.
var valueCodecs = [...]valueCodec{
	TypeInt32:   signedCodec[int32]("int32"),
	TypeInt64:   signedCodec[int64]("int64"),
	TypeFloat32: floatCodec[float32]("float32"),
	TypeFloat64: floatCodec[float64]("float64"),
	TypeUint32:  unsignedCodec[uint32]("uint32"),
	TypeUint64:  unsignedCodec[uint64]("uint64"),
	TypeBytes: {
		name:    "bytes",
		parse:   parseHexBytes,
		format:  hex.EncodeToString,
		compare: func(_, _ []byte) int { return 0 }, // byte sequences are unordered
	},
}

func signedCodec[T int32 | int64](name string) valueCodec {
	return numberCodec(name,
		func(s string, bits int) (T, error) {
			v, err := strconv.ParseInt(s, 10, bits)
			return T(v), err
		},
		func(v T, _ int) string { return strconv.FormatInt(int64(v), 10) })
}

func unsignedCodec[T uint32 | uint64](name string) valueCodec {
	return numberCodec(name,
		func(s string, bits int) (T, error) {
			v, err := strconv.ParseUint(s, 10, bits)
			return T(v), err
		},
		func(v T, _ int) string { return strconv.FormatUint(uint64(v), 10) })
}

func floatCodec[T float32 | float64](name string) valueCodec {
	return numberCodec(name,
		func(s string, bits int) (T, error) {
			v, err := strconv.ParseFloat(s, bits)
			return T(v), err
		},
		func(v T, bits int) string { return strconv.FormatFloat(float64(v), 'g', -1, bits) })
}

func numberCodec[T cmp.Ordered](name string, parse func(s string, bits int) (T, error), format func(v T, bits int) string) valueCodec {
	var zero T
	size := binary.Size(zero)
	bits := size * 8
	decode := func(b []byte) T {
		var v T
		_, _ = binary.Decode(b, binary.LittleEndian, &v)
		return v
	}
	return valueCodec{
		name: name,
		size: size,
		parse: func(s string) ([]byte, error) {
			v, err := parse(s, bits)
			if err != nil {
				return nil, err
			}
			return binary.Append(nil, binary.LittleEndian, v)
		},
		format:  func(b []byte) string { return format(decode(b), bits) },
		compare: func(a, b []byte) int { return cmp.Compare(decode(a), decode(b)) },
	}
}

// Valid reports whether t is a supported type, as when read from a file.
func (t ValueType) Valid() bool {
	return t >= 0 && int(t) < len(valueCodecs)
}

func (t ValueType) String() string {
	if !t.Valid() {
		return "unknown"
	}
	return valueCodecs[t].name
}

// Size returns the byte size of the type. For TypeBytes returns 0 (variable).
func (t ValueType) Size() int {
	if !t.Valid() {
		return 0
	}
	return valueCodecs[t].size
}

// ParseValueType converts a string name to ValueType.
func ParseValueType(s string) (ValueType, error) {
	for i, c := range valueCodecs {
		if c.name == s {
			return ValueType(i), nil
		}
	}
	return 0, fmt.Errorf("unknown value type %q", s)
}

// ValueTypeNames returns every supported type name, in declaration order.
func ValueTypeNames() []string {
	out := make([]string, len(valueCodecs))
	for i, c := range valueCodecs {
		out[i] = c.name
	}
	return out
}

// ParseValue converts a string to little-endian bytes for the given type.
// For TypeBytes, accepts hex string like "FF 00 AB" or "FF00AB".
func ParseValue(s string, t ValueType) ([]byte, error) {
	if !t.Valid() {
		return nil, fmt.Errorf("unknown value type %d", t)
	}
	return valueCodecs[t].parse(s)
}

// FormatValue converts little-endian bytes back to a human-readable string.
// Slices shorter than the type's fixed width render as "?" rather than
// panicking, since truncated reads are normal at region boundaries.
func FormatValue(b []byte, t ValueType) string {
	if !t.Valid() || len(b) < t.Size() {
		return "?"
	}
	return valueCodecs[t].format(b)
}

// CompareValues returns -1, 0, or 1. It returns 0 for TypeBytes and for
// slices shorter than the type's fixed width (guarding against panics on
// truncated reads).
func CompareValues(a, b []byte, t ValueType) int {
	if !t.Valid() || len(a) < t.Size() || len(b) < t.Size() {
		return 0
	}
	return valueCodecs[t].compare(a, b)
}

// parseHexBytes parses "FF 00 AB" or "FF00AB" into bytes.
func parseHexBytes(s string) ([]byte, error) {
	s = strings.ReplaceAll(s, " ", "")
	b, err := hex.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("invalid hex bytes %q: %w", s, err)
	}
	if len(b) == 0 {
		return nil, fmt.Errorf("empty byte sequence")
	}
	return b, nil
}
