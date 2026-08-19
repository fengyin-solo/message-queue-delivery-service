package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateConsumerGroup(e *model.ConsumerGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.consumergroup[e.ID] = e
	return nil
}
func (s *MemoryStore) GetConsumerGroup(id string) (*model.ConsumerGroup, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.consumergroup[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListConsumerGroups() []*model.ConsumerGroup {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.ConsumerGroup, 0, len(s.consumergroup))
	for _, e := range s.consumergroup {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateConsumerGroup(e *model.ConsumerGroup) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.consumergroup[e.ID]; !ok {
		return ErrNotFound
	}
	s.consumergroup[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteConsumerGroup(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.consumergroup[id]; !ok {
		return ErrNotFound
	}
	delete(s.consumergroup, id)
	return nil
}
