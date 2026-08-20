package model

type Record009Packet struct {
	ID string
	Topic string
	Items []string
	State string
	Version int
	Attempts int
}

// Snapshot 返回包的深拷贝，确保调用方对 Items 的后续修改不会
// 回写到原包（反之亦然）。批次之间必须完全隔开，因此切片必须深拷贝，
// 仅复制切片头会让两个包共享同一个底层数组。
func (p *Record009Packet) Snapshot() *Record009Packet {
	if p == nil {
		return nil
	}
	items := make([]string, len(p.Items))
	copy(items, p.Items)
	return &Record009Packet{ID: p.ID, Topic: p.Topic, Items: items, State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (p *Record009Packet) Ready() bool {
	return p != nil && p.Topic != "" && len(p.Items) > 0
}
