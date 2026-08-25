package chktrail

import (
	"github.com/LYH2263/go-chktrail/internal/chain"
	"github.com/LYH2263/go-chktrail/internal/segment"
)

func (t *Trail) ExportChain() (ChainSnapshot, error) {
	if err := t.checkOpen(); err != nil {
		return ChainSnapshot{}, err
	}
	snap := ChainSnapshot{
		NodeID:   t.opts.NodeID,
		Entries:  entriesFromChain(t.store.Snapshot()),
		Segments: segmentsFromReg(t.segments.List()),
		HeadHash: t.HeadHash(),
	}
	if t.audit != nil {
		t.audit.Printf("export entries=%d segments=%d", len(snap.Entries), len(snap.Segments))
	}
	return snap, nil
}

func (t *Trail) ImportChain(snap ChainSnapshot) error {
	if err := t.checkOpen(); err != nil {
		return err
	}
	entries := make([]chain.Entry, len(snap.Entries))
	for i, e := range snap.Entries {
		entries[i] = entryToChain(e)
	}
	t.store.ReplaceAll(entries)
	segs := make([]segment.Segment, len(snap.Segments))
	for i, s := range snap.Segments {
		segs[i] = segmentToReg(s)
	}
	t.segments.ReplaceAll(segs)
	t.syncAppendCount()
	if t.audit != nil {
		t.audit.Printf("import entries=%d segments=%d", len(entries), len(segs))
	}
	return nil
}
