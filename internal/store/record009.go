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

func (s *Record009Store) Get() *model.Record009Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record009Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record009Store) Apply(version int, state string) bool {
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
