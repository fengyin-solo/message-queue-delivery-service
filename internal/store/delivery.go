package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateDelivery(e *model.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.delivery[e.ID] = e
	return nil
}
func (s *MemoryStore) GetDelivery(id string) (*model.Delivery, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.delivery[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListDeliverys() []*model.Delivery {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Delivery, 0, len(s.delivery))
	for _, e := range s.delivery {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateDelivery(e *model.Delivery) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.delivery[e.ID]; !ok {
		return ErrNotFound
	}
	s.delivery[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteDelivery(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.delivery[id]; !ok {
		return ErrNotFound
	}
	delete(s.delivery, id)
	return nil
}
