package chktrail

import (
	"sync"

	"github.com/LYH2263/go-chktrail/internal/audit"
	"github.com/LYH2263/go-chktrail/internal/chain"
	"github.com/LYH2263/go-chktrail/internal/segment"
)

type Trail struct {
	opts           Options
	store          *chain.Store
	segments       *segment.Registry
	audit          *audit.Logger
	mu             sync.RWMutex
	closed         bool
	appends        int64
	truncs         int64
	entryListCache []Entry
}

func New(opts Options) (*Trail, error) {
	o := opts.withDefaults()
	t := &Trail{
		opts:     o,
		store:    chain.New(o.MaxEntries),
		segments: segment.NewRegistry(),
	}
	if o.AuditPath != "" {
		lg, err := audit.Open(o.AuditPath)
		if err != nil {
			return nil, err
		}
		t.audit = lg
	}
	return t, nil
}

func (t *Trail) Close() error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.closed = true
	if t.audit != nil {
		return t.audit.Close()
	}
	return nil
}

func (t *Trail) checkOpen() error {
	t.mu.RLock()
	defer t.mu.RUnlock()
	if t.closed {
		return ErrClosed
	}
	return nil
}

func (t *Trail) syncAppendCount() {
	t.mu.Lock()
	t.appends = int64(t.store.Len())
	t.mu.Unlock()
}
