package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateTopic 创建主题。
func (s *Service) CreateTopic(input model.Topic) (*model.Topic, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Topic{
		ID:         input.ID,
		Name:       input.Name,
		Partitions: input.Partitions,
		Retention:  input.Retention,
		Status:     input.Status,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateTopic(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListTopics 分页查询主题。
func (s *Service) ListTopics(filter model.TopicFilter, page, size int) ([]*model.Topic, int, error) {
	all := s.store.ListTopics()
	matched := make([]*model.Topic, 0, len(all))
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
		return []*model.Topic{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetTopic 按 ID 查询主题。
func (s *Service) GetTopic(id string) (*model.Topic, error) {
	return s.store.GetTopic(id)
}

// UpdateTopic 更新主题可编辑字段。
func (s *Service) UpdateTopic(id string, patch model.Topic) (*model.Topic, error) {
	exist, err := s.store.GetTopic(id)
	if err != nil {
		return nil, err
	}
	exist.Name = patch.Name
	exist.Partitions = patch.Partitions
	exist.Retention = patch.Retention
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateTopic(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteTopic 删除主题。
func (s *Service) DeleteTopic(id string) error {
	return s.store.DeleteTopic(id)
}
