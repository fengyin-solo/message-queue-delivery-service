package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateDeadLetter 创建死信。
func (s *Service) CreateDeadLetter(input model.DeadLetter) (*model.DeadLetter, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.DeadLetter{
		ID:         input.ID,
		MessageID:  input.MessageID,
		Reason:     input.Reason,
		EnqueuedAt: input.EnqueuedAt,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateDeadLetter(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListDeadLetters 分页查询死信。
func (s *Service) ListDeadLetters(filter model.DeadLetterFilter, page, size int) ([]*model.DeadLetter, int, error) {
	all := s.store.ListDeadLetters()
	matched := make([]*model.DeadLetter, 0, len(all))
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
		return []*model.DeadLetter{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetDeadLetter 按 ID 查询死信。
func (s *Service) GetDeadLetter(id string) (*model.DeadLetter, error) {
	return s.store.GetDeadLetter(id)
}

// UpdateDeadLetter 更新死信可编辑字段。
func (s *Service) UpdateDeadLetter(id string, patch model.DeadLetter) (*model.DeadLetter, error) {
	exist, err := s.store.GetDeadLetter(id)
	if err != nil {
		return nil, err
	}
	exist.MessageID = patch.MessageID
	exist.Reason = patch.Reason
	exist.EnqueuedAt = patch.EnqueuedAt
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDeadLetter(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteDeadLetter 删除死信。
func (s *Service) DeleteDeadLetter(id string) error {
	return s.store.DeleteDeadLetter(id)
}
