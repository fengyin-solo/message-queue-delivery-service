package store

import (
	"mq/internal/model"
)

func (s *MemoryStore) CreateTopic(e *model.Topic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.topic {
		if exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.topic[e.ID] = e
	return nil
}
func (s *MemoryStore) GetTopic(id string) (*model.Topic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.topic[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetTopicByName(v string) (*model.Topic, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.topic {
		if e.Name == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListTopics() []*model.Topic {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Topic, 0, len(s.topic))
	for _, e := range s.topic {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateTopic(e *model.Topic) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.topic[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.topic {
		if exist.ID != e.ID && exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.topic[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteTopic(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.topic[id]; !ok {
		return ErrNotFound
	}
	delete(s.topic, id)
	return nil
}
