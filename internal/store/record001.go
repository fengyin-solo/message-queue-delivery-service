package store

import (
	"sync"

	"mq/internal/model"
)

type Record001Store struct {
	mu sync.RWMutex
	packet *model.Record001Packet
	version int
}

func NewRecord001Store() *Record001Store {
	return &Record001Store{}
}

func (s *Record001Store) Save(p *model.Record001Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record001Store) Get() *model.Record001Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record001Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record001Store) Apply(version int, state string) bool {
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
