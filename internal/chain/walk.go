package chain

import "github.com/LYH2263/go-chktrail/internal/hashlink"

func ToViews(entries []Entry) []hashlink.EntryView {
	out := make([]hashlink.EntryView, len(entries))
	for i, e := range entries {
		out[i] = hashlink.EntryView{
			Seq:       e.Seq,
			SegmentID: e.SegmentID,
			Kind:      e.Kind,
			Payload:   append([]byte(nil), e.Payload...),
			PrevHash:  append([]byte(nil), e.PrevHash...),
			Hash:      append([]byte(nil), e.Hash...),
		}
	}
	return out
}

func HeadHash(entries []Entry) []byte {
	if len(entries) == 0 {
		return hashlink.GenesisHash()
	}
	h := entries[len(entries)-1].Hash
	out := make([]byte, len(h))
	copy(out, h)
	return out
}

func FilterSegment(entries []Entry, segmentID string) []Entry {
	var out []Entry
	for _, e := range entries {
		if e.SegmentID == segmentID {
			out = append(out, e)
		}
	}
	return out
}
