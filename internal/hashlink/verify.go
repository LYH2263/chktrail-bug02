package hashlink

type EntryView struct {
	Seq       uint64
	SegmentID string
	Kind      string
	Payload   []byte
	PrevHash  []byte
	Hash      []byte
}

type Break struct {
	AtSeq   uint64
	Message string
}

func VerifySequence(entries []EntryView) (bool, Break) {
	if len(entries) == 0 {
		return true, Break{}
	}
	var prev []byte
	for i, e := range entries {
		if i == 0 {
			if len(e.PrevHash) > 0 && !Equal(e.PrevHash, GenesisHash()) {
				return false, Break{AtSeq: e.Seq, Message: "first prev not genesis"}
			}
			prev = GenesisHash()
		} else {
			if !Equal(e.PrevHash, prev) {
				return false, Break{AtSeq: e.Seq, Message: "prev hash mismatch"}
			}
		}
		want := Link(prev, e.Seq, e.SegmentID, e.Kind, e.Payload)
		if !Equal(e.Hash, want) {
			return false, Break{AtSeq: e.Seq, Message: "hash mismatch"}
		}
		prev = e.Hash
	}
	return true, Break{}
}
