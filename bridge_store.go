package chktrail

import (
	"github.com/LYH2263/go-chktrail/internal/chain"
	"github.com/LYH2263/go-chktrail/internal/segment"
)

func entryToChain(e Entry) chain.Entry {
	return chain.Entry{
		Seq:       e.Seq,
		SegmentID: e.SegmentID,
		Kind:      e.Kind,
		Payload:   append([]byte(nil), e.Payload...),
		PrevHash:  append([]byte(nil), e.PrevHash...),
		Hash:      append([]byte(nil), e.Hash...),
		Created:   e.Created,
	}
}

func entryFromChain(e chain.Entry) Entry {
	return Entry{
		Seq:       e.Seq,
		SegmentID: e.SegmentID,
		Kind:      e.Kind,
		Payload:   append([]byte(nil), e.Payload...),
		PrevHash:  append([]byte(nil), e.PrevHash...),
		Hash:      append([]byte(nil), e.Hash...),
		Created:   e.Created,
	}
}

func entriesFromChain(entries []chain.Entry) []Entry {
	out := make([]Entry, len(entries))
	for i, e := range entries {
		out[i] = entryFromChain(e)
	}
	return out
}

func segmentToReg(s Segment) segment.Segment {
	return segment.Segment{
		ID:       s.ID,
		StartSeq: s.StartSeq,
		EndSeq:   s.EndSeq,
		RootHash: append([]byte(nil), s.RootHash...),
		Sealed:   s.Sealed,
		SealedAt: s.SealedAt,
	}
}

func segmentFromReg(s segment.Segment) Segment {
	return Segment{
		ID:       s.ID,
		StartSeq: s.StartSeq,
		EndSeq:   s.EndSeq,
		RootHash: append([]byte(nil), s.RootHash...),
		Sealed:   s.Sealed,
		SealedAt: s.SealedAt,
	}
}

func segmentsFromReg(segs []segment.Segment) []Segment {
	out := make([]Segment, len(segs))
	for i, s := range segs {
		out[i] = segmentFromReg(s)
	}
	return out
}
