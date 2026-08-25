package segment

import (
	"errors"
	"sync"
	"time"
)

var (
	ErrDuplicate = errors.New("segment: duplicate id")
	ErrNotFound  = errors.New("segment: not found")
	ErrSealed    = errors.New("segment: sealed")
)

type Segment struct {
	ID       string
	StartSeq uint64
	EndSeq   uint64
	RootHash []byte
	Sealed   bool
	SealedAt time.Time
}

type Registry struct {
	mu       sync.RWMutex
	segments map[string]*Segment
	order    []string
}

func NewRegistry() *Registry {
	return &Registry{segments: make(map[string]*Segment)}
}

func (r *Registry) EnsureOpen(id string, startSeq uint64) (*Segment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if s, ok := r.segments[id]; ok {
		if s.Sealed {
			return nil, ErrSealed
		}
		return s, nil
	}
	s := &Segment{ID: id, StartSeq: startSeq, EndSeq: startSeq}
	r.segments[id] = s
	r.order = append(r.order, id)
	return s, nil
}

func (r *Registry) Touch(id string, seq uint64, root []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.segments[id]
	if !ok {
		return ErrNotFound
	}
	if s.Sealed {
		return ErrSealed
	}
	if seq > s.EndSeq {
		s.EndSeq = seq
	}
	if len(root) > 0 {
		copyRoot := make([]byte, len(root))
		copy(copyRoot, root)
		s.RootHash = copyRoot
	}
	return nil
}

func (r *Registry) Seal(id string, root []byte) (Segment, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.segments[id]
	if !ok {
		return Segment{}, ErrNotFound
	}
	if s.Sealed {
		return Segment{}, ErrSealed
	}
	s.Sealed = true
	s.SealedAt = time.Now()
	if len(root) > 0 {
		copyRoot := make([]byte, len(root))
		copy(copyRoot, root)
		s.RootHash = copyRoot
	}
	return *s, nil
}

func (r *Registry) Get(id string) (Segment, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.segments[id]
	if !ok {
		return Segment{}, false
	}
	cp := *s
	if len(s.RootHash) > 0 {
		cp.RootHash = make([]byte, len(s.RootHash))
		copy(cp.RootHash, s.RootHash)
	}
	return cp, true
}

func (r *Registry) List() []Segment {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Segment, 0, len(r.order))
	for _, id := range r.order {
		s := r.segments[id]
		cp := *s
		if len(s.RootHash) > 0 {
			cp.RootHash = make([]byte, len(s.RootHash))
			copy(cp.RootHash, s.RootHash)
		}
		out = append(out, cp)
	}
	return out
}

func (r *Registry) ReplaceAll(segs []Segment) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.segments = make(map[string]*Segment, len(segs))
	r.order = make([]string, 0, len(segs))
	for _, s := range segs {
		cp := s
		if len(s.RootHash) > 0 {
			cp.RootHash = make([]byte, len(s.RootHash))
			copy(cp.RootHash, s.RootHash)
		}
		r.segments[s.ID] = &cp
		r.order = append(r.order, s.ID)
	}
}

func (r *Registry) SealedCount() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	n := 0
	for _, s := range r.segments {
		if s.Sealed {
			n++
		}
	}
	return n
}

func (r *Registry) CapEndSeq(maxSeq uint64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.segments {
		if s.EndSeq > maxSeq {
			s.EndSeq = maxSeq
		}
		if s.StartSeq > maxSeq {
			s.StartSeq = maxSeq
		}
	}
}
