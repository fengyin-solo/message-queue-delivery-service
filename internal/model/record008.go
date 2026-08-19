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
	return &Record008Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record008Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
