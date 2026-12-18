package app

import (
	"fmt"
	"slices"
	"sync"
)

// maxSnapshotBytes bounds the total size of retained region snapshots. Each
// /api/snapshot/take keeps its buffer for a later diff; without a cap a long
// session could pin gigabytes.
const maxSnapshotBytes = 64 << 20

func (s *State) SetSnapshotFor(t Target, addr uintptr, data []byte) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.currentTargetLocked(t) {
		return fmt.Errorf("process changed")
	}
	s.snapshots.set(addr, data)
	return nil
}

func (s *State) SnapshotFor(t Target, addr uintptr) ([]byte, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.currentTargetLocked(t) {
		return nil, fmt.Errorf("process changed")
	}
	return s.snapshots.get(addr), nil
}

// snapshotStore keeps region snapshots for later diffing, evicting the oldest
// once the retained bytes exceed maxBytes.
type snapshotStore struct {
	mu       sync.Mutex
	maxBytes int
	bytes    int
	data     map[uintptr][]byte
	order    []uintptr // insertion order, oldest first
}

func newSnapshotStore(maxBytes int) *snapshotStore {
	return &snapshotStore{maxBytes: maxBytes, data: make(map[uintptr][]byte)}
}

func (st *snapshotStore) set(addr uintptr, data []byte) {
	cp := slices.Clone(data)

	st.mu.Lock()
	defer st.mu.Unlock()

	if old, ok := st.data[addr]; ok {
		st.bytes -= len(old)
		st.order = slices.DeleteFunc(st.order, func(a uintptr) bool { return a == addr })
	}
	st.data[addr] = cp
	st.order = append(st.order, addr)
	st.bytes += len(cp)

	for st.bytes > st.maxBytes && len(st.order) > 1 {
		oldest := st.order[0]
		st.order = st.order[1:]
		st.bytes -= len(st.data[oldest])
		delete(st.data, oldest)
	}
}

func (st *snapshotStore) get(addr uintptr) []byte {
	st.mu.Lock()
	defer st.mu.Unlock()
	return st.data[addr]
}

func (st *snapshotStore) clear() {
	st.mu.Lock()
	defer st.mu.Unlock()
	clear(st.data)
	st.order = nil
	st.bytes = 0
}
