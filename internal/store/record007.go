package store

import (
	"sync"

	"mq/internal/model"
)

type Record007Store struct {
	mu sync.RWMutex
	packet *model.Record007Packet
	version int
}

func NewRecord007Store() *Record007Store {
	return &Record007Store{}
}

func (s *Record007Store) Save(p *model.Record007Packet) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.packet = p.Snapshot()
	s.version = p.Version
}

func (s *Record007Store) Get() *model.Record007Packet {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.packet == nil {
		return nil
	}
	p := s.packet
	return &model.Record007Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record007Store) Apply(version int, state string) bool {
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
