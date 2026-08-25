package hashlink

import (
	"crypto/sha256"
	"encoding/hex"
)

const genesis = "chktrail-genesis"

func GenesisHash() []byte {
	h := sha256.Sum256([]byte(genesis))
	out := make([]byte, len(h))
	copy(out, h[:])
	return out
}

func Link(prev []byte, seq uint64, segmentID, kind string, payload []byte) []byte {
	h := sha256.New()
	if len(prev) > 0 {
		h.Write(prev)
	} else {
		h.Write(GenesisHash())
	}
	var buf [8]byte
	for i := 0; i < 8; i++ {
		buf[i] = byte(seq >> (8 * (7 - i)))
	}
	h.Write(buf[:])
	h.Write([]byte(segmentID))
	h.Write([]byte{0})
	h.Write([]byte(kind))
	h.Write([]byte{0})
	h.Write(payload)
	sum := h.Sum(nil)
	out := make([]byte, len(sum))
	copy(out, sum)
	return out
}

func Equal(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var v byte
	for i := range a {
		v |= a[i] ^ b[i]
	}
	return v == 0
}

func Hex(b []byte) string {
	return hex.EncodeToString(b)
}

func SegmentRoot(prevRoot []byte, tailHash []byte, startSeq, endSeq uint64) []byte {
	h := sha256.New()
	if len(prevRoot) > 0 {
		h.Write(prevRoot)
	} else {
		h.Write(GenesisHash())
	}
	h.Write(tailHash)
	var buf [8]byte
	for i := 0; i < 8; i++ {
		buf[i] = byte(startSeq >> (8 * (7 - i)))
	}
	h.Write(buf[:])
	for i := 0; i < 8; i++ {
		buf[i] = byte(endSeq >> (8 * (7 - i)))
	}
	h.Write(buf[:])
	sum := h.Sum(nil)
	out := make([]byte, len(sum))
	copy(out, sum)
	return out
}
