package model

type Record004Packet struct {
	ID string
	Topic string
	Items []string
	State string
	Version int
	Attempts int
}

func (p *Record004Packet) Snapshot() *Record004Packet {
	if p == nil {
		return nil
	}
	return &Record004Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record004Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
