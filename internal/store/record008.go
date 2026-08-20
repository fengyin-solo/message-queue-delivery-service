package store

import (
	"sync"

	"mq/internal/model"
)

type Record008Store struct {
	mu sync.RWMutex
	packet *model.Record008Packet
	version int
}

func NewRecord008Store() *Record008Store {
	return &Record008Store{}
}

func (s *Record008Store) Save(p *model.Record008Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record008Store) Get() *model.Record008Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record008Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record008Store) Apply(version int, state string) bool {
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
