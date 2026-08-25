package chktrail_test

import (
	"context"
	"testing"

	ct "github.com/LYH2263/go-chktrail"
)

func newTrail(t *testing.T) *ct.Trail {
	t.Helper()
	tr, err := ct.New(ct.Options{MaxEntries: 1024})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tr.Close() })
	return tr
}

func mustAppend(t *testing.T, tr *ct.Trail, seg, kind string, payload []byte) ct.Entry {
	t.Helper()
	e, err := tr.Append(context.Background(), seg, kind, payload)
	if err != nil {
		t.Fatal(err)
	}
	return e
}
