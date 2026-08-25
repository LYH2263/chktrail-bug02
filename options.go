package chktrail

type Options struct {
	NodeID     string
	MaxEntries int
	AuditPath  string
}

func (o Options) withDefaults() Options {
	if o.NodeID == "" {
		o.NodeID = "local"
	}
	if o.MaxEntries <= 0 {
		o.MaxEntries = 65536
	}
	return o
}
