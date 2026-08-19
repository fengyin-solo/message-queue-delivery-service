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
	return &model.Record010Packet{ID: p.ID, Topic: p.Topic, Items: append([]string(nil), p.Items...), State: p.State, Version: p.Version, Attempts: p.Attempts}
}

func (s *Record010Store) Apply(version int, state string) bool {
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
