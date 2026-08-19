package store

import (
	"sync"

	"mq/internal/model"
)

type Record004Store struct {
	mu sync.RWMutex
	packet *model.Record004Packet
	version int
}

func NewRecord004Store() *Record004Store {
	return &Record004Store{}
}

func (s *Record004Store) Save(p *model.Record004Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record004Store) Get() *model.Record004Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record004Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record004Store) Apply(version int, state string) bool {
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
