package model

type Record007Packet struct {
	ID string
	Topic string
	Items []string
	State string
	Version int
	Attempts int
}

func (p *Record007Packet) Snapshot() *Record007Packet {
	if p == nil {
		return nil
	}
	return &Record007Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record007Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
