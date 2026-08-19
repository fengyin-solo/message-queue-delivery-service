package model

type Record010Packet struct {
	ID string
	Topic string
	Items []string
	State string
	Version int
	Attempts int
}

func (p *Record010Packet) Snapshot() *Record010Packet {
	if p == nil {
		return nil
	}
	return &Record010Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record010Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
