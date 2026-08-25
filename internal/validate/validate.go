package validate

import (
	"errors"
	"strings"
)

var ErrBad = errors.New("validate: bad input")

func SegmentID(id string) error {
	if id == "" || len(id) > 128 {
		return ErrBad
	}
	if strings.ContainsAny(id, "/\\ \t\n") {
		return ErrBad
	}
	return nil
}

func Kind(kind string) error {
	if kind == "" || len(kind) > 64 {
		return ErrBad
	}
	if strings.ContainsAny(kind, "\n\r\x00") {
		return ErrBad
	}
	return nil
}

type AppendInput struct {
	SegmentID string
	Kind      string
	Payload   []byte
}

func Append(in AppendInput) error {
	if err := SegmentID(in.SegmentID); err != nil {
		return err
	}
	if err := Kind(in.Kind); err != nil {
		return err
	}
	if len(in.Payload) > 1<<20 {
		return ErrBad
	}
	return nil
}

func TruncateCount(n uint64, max uint64) error {
	if n > max {
		return ErrBad
	}
	return nil
}
