package store

import (
	"sync"

	"mq/internal/model"
)

type Record010Store struct {
	mu sync.RWMutex
	packet *model.Record010Packet
	version int
}

func NewRecord010Store() *Record010Store {
	return &Record010Store{}
}

func (s *Record010Store) Save(p *model.Record010Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record010Store) Get() *model.Record010Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return p
}

func (s *Record010Store) Apply(version int, state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	// 只接受更新的版本，旧版本（回滚/过期投递）不能覆盖最终结果。
	if version < s.version {
		return false
	}
	s.version = version
	if s.packet != nil {
		s.packet.State = state
		s.packet.Version = version
	}
	return true
}
