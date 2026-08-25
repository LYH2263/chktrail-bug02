package chktrail

import "errors"

var (
	ErrClosed        = errors.New("chktrail: trail closed")
	ErrNotFound      = errors.New("chktrail: entry not found")
	ErrBrokenChain   = errors.New("chktrail: hash chain broken")
	ErrBadInput      = errors.New("chktrail: bad input")
	ErrSegmentSealed = errors.New("chktrail: segment already sealed")
	ErrTruncateRange = errors.New("chktrail: truncate out of range")
)
