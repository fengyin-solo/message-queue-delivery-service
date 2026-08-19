package store

import (
	"sync"

	"mq/internal/model"
)

type Record005Store struct {
	mu sync.RWMutex
	packet *model.Record005Packet
	version int
}

func NewRecord005Store() *Record005Store {
	return &Record005Store{}
}

func (s *Record005Store) Save(p *model.Record005Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record005Store) Get() *model.Record005Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return p
}

func (s *Record005Store) Apply(version int, state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	
	s.version = version
	if s.packet != nil {
		s.packet.State = state
		s.packet.Version = version
	}
	return true
}
