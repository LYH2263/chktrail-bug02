package chktrail

import (
	"context"

	"github.com/LYH2263/go-chktrail/internal/chain"
	"github.com/LYH2263/go-chktrail/internal/hashlink"
	"github.com/LYH2263/go-chktrail/internal/segment"
	"github.com/LYH2263/go-chktrail/internal/validate"
)

func (t *Trail) SealSegment(ctx context.Context, segmentID string) (Segment, error) {
	if err := ctx.Err(); err != nil {
		return Segment{}, err
	}
	if err := t.checkOpen(); err != nil {
		return Segment{}, err
	}
	if err := validate.SegmentID(segmentID); err != nil {
		return Segment{}, ErrBadInput
	}
	entries := chain.FilterSegment(t.store.Snapshot(), segmentID)
	if len(entries) == 0 {
		return Segment{}, ErrNotFound
	}
	root := hashlink.SegmentRoot(nil, entries[len(entries)-1].Hash, entries[0].Seq, entries[len(entries)-1].Seq)
	seg, err := t.segments.Seal(segmentID, root)
	if err != nil {
		switch err {
		case segment.ErrNotFound:
			return Segment{}, ErrNotFound
		case segment.ErrSealed:
			return Segment{}, ErrSegmentSealed
		default:
			return Segment{}, err
		}
	}
	if t.audit != nil {
		t.audit.Printf("seal segment=%s end=%d", segmentID, seg.EndSeq)
	}
	return segmentFromReg(seg), nil
}

func (t *Trail) ListSegments() []Segment {
	return segmentsFromReg(t.segments.List())
}

func (t *Trail) GetSegment(id string) (Segment, error) {
	if err := t.checkOpen(); err != nil {
		return Segment{}, err
	}
	s, ok := t.segments.Get(id)
	if !ok {
		return Segment{}, ErrNotFound
	}
	return segmentFromReg(s), nil
}
