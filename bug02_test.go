package chktrail_test

import (
	"testing"
)

func TestBug02_ListEntriesIsolate(t *testing.T) {
	tr := newTrail(t)
	mustAppend(t, tr, "s1", "a", []byte("1"))
	entries := tr.ListEntries()
	if len(entries) == 0 {
		t.Fatal("no entries")
	}
	entries[0].Kind = "mutated"
	entries2 := tr.ListEntries()
	if entries2[0].Kind == "mutated" {
		t.Fatal("list alias")
	}
}
