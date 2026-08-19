package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateDeadLetter(e *model.DeadLetter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deadletter[e.ID] = e
	return nil
}
func (s *MemoryStore) GetDeadLetter(id string) (*model.DeadLetter, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.deadletter[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListDeadLetters() []*model.DeadLetter {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.DeadLetter, 0, len(s.deadletter))
	for _, e := range s.deadletter {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateDeadLetter(e *model.DeadLetter) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deadletter[e.ID]; !ok {
		return ErrNotFound
	}
	s.deadletter[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteDeadLetter(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.deadletter[id]; !ok {
		return ErrNotFound
	}
	delete(s.deadletter, id)
	return nil
}
