package chktrail

import (
	"context"
	"time"

	"github.com/LYH2263/go-chktrail/internal/chain"
	"github.com/LYH2263/go-chktrail/internal/hashlink"
	"github.com/LYH2263/go-chktrail/internal/validate"
)

func (t *Trail) Append(ctx context.Context, segmentID, kind string, payload []byte) (Entry, error) {
	if err := ctx.Err(); err != nil {
		return Entry{}, err
	}
	if err := t.checkOpen(); err != nil {
		return Entry{}, err
	}
	if err := validate.Append(validate.AppendInput{
		SegmentID: segmentID,
		Kind:      kind,
		Payload:   payload,
	}); err != nil {
		return Entry{}, ErrBadInput
	}
	snap := t.store.Snapshot()
	var prev []byte
	if len(snap) > 0 {
		prev = snap[len(snap)-1].Hash
	} else {
		prev = hashlink.GenesisHash()
	}
	seq := uint64(len(snap) + 1)
	if len(snap) > 0 {
		seq = snap[len(snap)-1].Seq + 1
	}
	seg, err := t.segments.EnsureOpen(segmentID, seq)
	if err != nil {
		return Entry{}, ErrSegmentSealed
	}
	_ = seg
	payloadCopy := append([]byte(nil), payload...)
	hash := hashlink.Link(prev, seq, segmentID, kind, payloadCopy)
	e := chain.Entry{
		Seq:       seq,
		SegmentID: segmentID,
		Kind:      kind,
		Payload:   payloadCopy,
		PrevHash:  append([]byte(nil), prev...),
		Hash:      hash,
		Created:   time.Now(),
	}
	if err := t.store.Append(e); err != nil {
		return Entry{}, ErrBadInput
	}
	_ = t.segments.Touch(segmentID, seq, hash)
	t.mu.Lock()
	t.appends++
	t.mu.Unlock()
	if t.audit != nil {
		t.audit.Printf("append seq=%d seg=%s kind=%s", seq, segmentID, kind)
	}
	return entryFromChain(e), nil
}
