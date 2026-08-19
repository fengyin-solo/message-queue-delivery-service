package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateMessage 创建消息。
func (s *Service) CreateMessage(input model.Message) (*model.Message, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Message{
		ID:        input.ID,
		TopicID:   input.TopicID,
		Key:       input.Key,
		Payload:   input.Payload,
		Status:    input.Status,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreateMessage(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListMessages 分页查询消息。
func (s *Service) ListMessages(filter model.MessageFilter, page, size int) ([]*model.Message, int, error) {
	all := s.store.ListMessages()
	matched := make([]*model.Message, 0, len(all))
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
		return []*model.Message{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetMessage 按 ID 查询消息。
func (s *Service) GetMessage(id string) (*model.Message, error) {
	return s.store.GetMessage(id)
}

// UpdateMessage 更新消息可编辑字段。
func (s *Service) UpdateMessage(id string, patch model.Message) (*model.Message, error) {
	exist, err := s.store.GetMessage(id)
	if err != nil {
		return nil, err
	}
	exist.TopicID = patch.TopicID
	exist.Key = patch.Key
	exist.Payload = patch.Payload
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateMessage(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteMessage 删除消息。
func (s *Service) DeleteMessage(id string) error {
	return s.store.DeleteMessage(id)
}
