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
	// 深拷贝 Items，避免外部对原切片的修改污染已落库的审计记录。
	items := make([]string, len(p.Items))
	copy(items, p.Items)
	return &Record010Packet{ID: p.ID, Topic: p.Topic, Items: items, State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record010Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
