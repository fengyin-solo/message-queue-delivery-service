package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateSubscriber 创建订阅者。
func (s *Service) CreateSubscriber(input model.Subscriber) (*model.Subscriber, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Subscriber{
		ID:        input.ID,
		TopicID:   input.TopicID,
		Name:      input.Name,
		Endpoint:  input.Endpoint,
		Filter:    input.Filter,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreateSubscriber(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListSubscribers 分页查询订阅者。
func (s *Service) ListSubscribers(filter model.SubscriberFilter, page, size int) ([]*model.Subscriber, int, error) {
	all := s.store.ListSubscribers()
	matched := make([]*model.Subscriber, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Subscriber{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetSubscriber 按 ID 查询订阅者。
func (s *Service) GetSubscriber(id string) (*model.Subscriber, error) {
	return s.store.GetSubscriber(id)
}

// UpdateSubscriber 更新订阅者可编辑字段。
func (s *Service) UpdateSubscriber(id string, patch model.Subscriber) (*model.Subscriber, error) {
	exist, err := s.store.GetSubscriber(id)
	if err != nil {
		return nil, err
	}
	exist.TopicID = patch.TopicID
	exist.Name = patch.Name
	exist.Endpoint = patch.Endpoint
	exist.Filter = patch.Filter
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateSubscriber(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteSubscriber 删除订阅者。
func (s *Service) DeleteSubscriber(id string) error {
	return s.store.DeleteSubscriber(id)
}
