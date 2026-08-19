package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateConsumerGroup 创建消费组。
func (s *Service) CreateConsumerGroup(input model.ConsumerGroup) (*model.ConsumerGroup, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.ConsumerGroup{
		ID:        input.ID,
		TopicID:   input.TopicID,
		Name:      input.Name,
		Offset:    input.Offset,
		Members:   input.Members,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreateConsumerGroup(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListConsumerGroups 分页查询消费组。
func (s *Service) ListConsumerGroups(filter model.ConsumerGroupFilter, page, size int) ([]*model.ConsumerGroup, int, error) {
	all := s.store.ListConsumerGroups()
	matched := make([]*model.ConsumerGroup, 0, len(all))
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
		return []*model.ConsumerGroup{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetConsumerGroup 按 ID 查询消费组。
func (s *Service) GetConsumerGroup(id string) (*model.ConsumerGroup, error) {
	return s.store.GetConsumerGroup(id)
}

// UpdateConsumerGroup 更新消费组可编辑字段。
func (s *Service) UpdateConsumerGroup(id string, patch model.ConsumerGroup) (*model.ConsumerGroup, error) {
	exist, err := s.store.GetConsumerGroup(id)
	if err != nil {
		return nil, err
	}
	exist.TopicID = patch.TopicID
	exist.Name = patch.Name
	exist.Offset = patch.Offset
	exist.Members = patch.Members
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateConsumerGroup(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteConsumerGroup 删除消费组。
func (s *Service) DeleteConsumerGroup(id string) error {
	return s.store.DeleteConsumerGroup(id)
}
