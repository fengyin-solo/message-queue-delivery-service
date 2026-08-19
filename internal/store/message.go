package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateMessage(e *model.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.message[e.ID] = e
	return nil
}
func (s *MemoryStore) GetMessage(id string) (*model.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.message[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListMessages() []*model.Message {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Message, 0, len(s.message))
	for _, e := range s.message {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateMessage(e *model.Message) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.message[e.ID]; !ok {
		return ErrNotFound
	}
	s.message[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteMessage(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.message[id]; !ok {
		return ErrNotFound
	}
	delete(s.message, id)
	return nil
}
