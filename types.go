package chktrail

import "time"

type Entry struct {
	Seq       uint64
	SegmentID string
	Kind      string
	Payload   []byte
	PrevHash  []byte
	Hash      []byte
	Created   time.Time
}

type Segment struct {
	ID       string
	StartSeq uint64
	EndSeq   uint64
	RootHash []byte
	Sealed   bool
	SealedAt time.Time
}

type ChainSnapshot struct {
	NodeID   string
	Entries  []Entry
	Segments []Segment
	HeadHash []byte
}

type VerifyReport struct {
	OK           bool
	Entries      int
	BrokenAt     uint64
	Message      string
	SegmentsOK   int
	SegmentsFail int
}

type Stats struct {
	EntriesTotal  int
	SegmentsTotal int
	SealedCount   int
	AppendCount   int64
	TruncateCount int64
}

type Health struct {
	OK     bool
	Closed bool
	NodeID string
}
