package store

import (
	"sync"

	"mq/internal/model"
)

type Record009Store struct {
	mu sync.RWMutex
	packet *model.Record009Packet
	version int
}

func NewRecord009Store() *Record009Store {
	return &Record009Store{}
}

func (s *Record009Store) Save(p *model.Record009Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

// Get 返回内部包的快照，而非内部指针。这样调用方对返回值的任何修改
// 都不会回写到缓存（“缓存查询”不泄漏内部可变状态），批次数据相互隔开。
func (s *Record009Store) Get() *model.Record009Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	return s.packet.Snapshot()
}

// Apply 仅在 version 严格大于当前版本时才覆盖状态。
// 旧批次（如迟到的 A 批重试）的 version 更小，必须被丢弃，
// 否则旧批次会把新批次的最终状态（如 delivered）覆盖回旧状态（如 pending）。
func (s *Record009Store) Apply(version int, state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.packet == nil {
		return false
	}
	if version <= s.version {
		// 迟到或重复的旧批次，不应覆盖更新的批次状态
		return false
	}
	s.version = version
	s.packet.State = state
	s.packet.Version = version
	return true
}
