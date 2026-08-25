package chain

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrFull       = errors.New("chain: capacity full")
	ErrEmpty      = errors.New("chain: empty")
	ErrOutOfRange = errors.New("chain: out of range")
)

type Entry struct {
	Seq       uint64
	SegmentID string
	Kind      string
	Payload   []byte
	PrevHash  []byte
	Hash      []byte
	Created   time.Time
}

type Store struct {
	mu      sync.RWMutex
	entries []Entry
	max     int
	nextSeq uint64
}

func New(max int) *Store {
	return &Store{entries: make([]Entry, 0, 64), max: max, nextSeq: 1}
}

func (s *Store) Append(e Entry) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.entries) >= s.max {
		return ErrFull
	}
	if e.Seq == 0 {
		e.Seq = s.nextSeq
	}
	if e.Seq < s.nextSeq {
		return ErrOutOfRange
	}
	if e.Created.IsZero() {
		e.Created = time.Now()
	}
	s.entries = append(s.entries, cloneEntry(e))
	s.nextSeq = e.Seq + 1
	return nil
}

func (s *Store) Truncate(keep uint64) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if keep == 0 {
		s.entries = s.entries[:0]
		s.nextSeq = 1
		return nil
	}
	idx := int(keep)
	if idx > len(s.entries) {
		return ErrOutOfRange
	}
	s.entries = s.entries[:idx]
	if len(s.entries) == 0 {
		s.nextSeq = 1
	} else {
		s.nextSeq = s.entries[len(s.entries)-1].Seq + 1
	}
	return nil
}

func (s *Store) Len() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.entries)
}

func (s *Store) Head() (Entry, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if len(s.entries) == 0 {
		return Entry{}, false
	}
	return cloneEntry(s.entries[len(s.entries)-1]), true
}

func (s *Store) Snapshot() []Entry {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]Entry, len(s.entries))
	for i, e := range s.entries {
		out[i] = cloneEntry(e)
	}
	return out
}

func (s *Store) ReplaceAll(entries []Entry) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = make([]Entry, len(entries))
	var maxSeq uint64
	for i, e := range entries {
		s.entries[i] = cloneEntry(e)
		if e.Seq >= maxSeq {
			maxSeq = e.Seq
		}
	}
	if maxSeq == 0 {
		s.nextSeq = 1
	} else {
		s.nextSeq = maxSeq + 1
	}
}

func cloneEntry(e Entry) Entry {
	cp := e
	if len(e.Payload) > 0 {
		cp.Payload = make([]byte, len(e.Payload))
		copy(cp.Payload, e.Payload)
	}
	if len(e.PrevHash) > 0 {
		cp.PrevHash = make([]byte, len(e.PrevHash))
		copy(cp.PrevHash, e.PrevHash)
	}
	if len(e.Hash) > 0 {
		cp.Hash = make([]byte, len(e.Hash))
		copy(cp.Hash, e.Hash)
	}
	return cp
}
