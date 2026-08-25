package chktrail

func (t *Trail) Health() Health {
	t.mu.RLock()
	defer t.mu.RUnlock()
	return Health{OK: !t.closed, Closed: t.closed, NodeID: t.opts.NodeID}
}

func (t *Trail) Stats() Stats {
	return Stats{
		EntriesTotal:  t.store.Len(),
		SegmentsTotal: len(t.segments.List()),
		SealedCount:   t.segments.SealedCount(),
		AppendCount:   t.appends,
		TruncateCount: t.truncs,
	}
}
