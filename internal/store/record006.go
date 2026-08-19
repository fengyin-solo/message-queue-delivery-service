package store

import (
	"sync"

	"mq/internal/model"
)

type Record006Store struct {
	mu sync.RWMutex
	packet *model.Record006Packet
	version int
}

func NewRecord006Store() *Record006Store {
	return &Record006Store{}
}

func (s *Record006Store) Save(p *model.Record006Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record006Store) Get() *model.Record006Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record006Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record006Store) Apply(version int, state string) bool {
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
