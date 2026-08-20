package model

type Record008Packet struct {
	ID string
	Topic string
	Items []string
	State string
	Version int
	Attempts int
}

func (p *Record008Packet) Snapshot() *Record008Packet {
	if p == nil {
		return nil
	}
	// A committed snapshot must be immutable: copy the backing array so a
	// later request mutating the caller's slice cannot retroactively change
	// what was persisted. Otherwise the saved record drifts away from the
	// final committed state.
	items := make([]string, len(p.Items))
	copy(items, p.Items)
	return &Record008Packet{ID: p.ID, Topic: p.Topic, Items: items, State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record008Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
