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
	return p
}

// Apply transitions the stored packet to state at version. It enforces
// optimistic concurrency: an update from an older attempt (version < current)
// is rejected so that a late-arriving retry can never overwrite the final
// committed state. The success event is only ever consistent with the newest
// committed version.
func (s *Record008Store) Apply(version int, state string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if version < s.version {
		return false
	}
	s.version = version
	if s.packet != nil {
		s.packet.State = state
		s.packet.Version = version
	}
	return true
}
