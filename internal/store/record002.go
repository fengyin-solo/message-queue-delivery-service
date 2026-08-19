package store

import (
	"sync"

	"mq/internal/model"
)

type Record002Store struct {
	mu sync.RWMutex
	packet *model.Record002Packet
	version int
}

func NewRecord002Store() *Record002Store {
	return &Record002Store{}
}

func (s *Record002Store) Save(p *model.Record002Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record002Store) Get() *model.Record002Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record002Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record002Store) Apply(version int, state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version < s.version { return false }
	s.version = version
	if s.packet != nil {
		s.packet.State = state
		s.packet.Version = version
	}
	return true
}
