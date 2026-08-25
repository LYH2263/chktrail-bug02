package chktrail

import (
	"context"

	"github.com/LYH2263/go-chktrail/internal/validate"
)

func (t *Trail) Truncate(ctx context.Context, keep uint64) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := t.checkOpen(); err != nil {
		return err
	}
	cur := uint64(t.store.Len())
	if err := validate.TruncateCount(keep, cur); err != nil {
		return ErrTruncateRange
	}
	if err := t.store.Truncate(keep); err != nil {
		return ErrTruncateRange
	}
	t.mu.Lock()
	t.truncs++
	t.mu.Unlock()
	if t.audit != nil {
		t.audit.Printf("truncate keep=%d", keep)
	}
	var capSeq uint64
	if keep > 0 {
		snap := t.store.Snapshot()
		if len(snap) > 0 {
			capSeq = snap[len(snap)-1].Seq
		}
	}
	t.segments.CapEndSeq(capSeq)
	return nil
}
