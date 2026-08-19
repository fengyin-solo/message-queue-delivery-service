package store

import (
	"sync"

	"mq/internal/model"
)

type Record003Store struct {
	mu sync.RWMutex
	packet *model.Record003Packet
	version int
}

func NewRecord003Store() *Record003Store {
	return &Record003Store{}
}

func (s *Record003Store) Save(p *model.Record003Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record003Store) Get() *model.Record003Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record003Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record003Store) Apply(version int, state string) bool {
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
