package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateSubscriber(e *model.Subscriber) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.subscriber[e.ID] = e
	return nil
}
func (s *MemoryStore) GetSubscriber(id string) (*model.Subscriber, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.subscriber[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListSubscribers() []*model.Subscriber {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Subscriber, 0, len(s.subscriber))
	for _, e := range s.subscriber {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateSubscriber(e *model.Subscriber) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subscriber[e.ID]; !ok {
		return ErrNotFound
	}
	s.subscriber[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteSubscriber(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.subscriber[id]; !ok {
		return ErrNotFound
	}
	delete(s.subscriber, id)
	return nil
}
