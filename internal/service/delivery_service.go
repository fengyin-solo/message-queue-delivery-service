package service

import (
	"sort"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

// CreateDelivery 创建投递记录。
func (s *Service) CreateDelivery(input model.Delivery) (*model.Delivery, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Delivery{
		ID:           input.ID,
		MessageID:    input.MessageID,
		SubscriberID: input.SubscriberID,
		Attempts:     input.Attempts,
		Status:       input.Status,
		NextRetryAt:  input.NextRetryAt,
		LastError:    input.LastError,
		CreatedAt:    input.CreatedAt,
		UpdatedAt:    input.UpdatedAt,
	}
	if err := s.store.CreateDelivery(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListDeliverys 分页查询投递记录。
func (s *Service) ListDeliverys(filter model.DeliveryFilter, page, size int) ([]*model.Delivery, int, error) {
	all := s.store.ListDeliverys()
	matched := make([]*model.Delivery, 0, len(all))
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
		return []*model.Delivery{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetDelivery 按 ID 查询投递记录。
func (s *Service) GetDelivery(id string) (*model.Delivery, error) {
	return s.store.GetDelivery(id)
}

// UpdateDelivery 更新投递记录可编辑字段。
func (s *Service) UpdateDelivery(id string, patch model.Delivery) (*model.Delivery, error) {
	exist, err := s.store.GetDelivery(id)
	if err != nil {
		return nil, err
	}
	exist.MessageID = patch.MessageID
	exist.SubscriberID = patch.SubscriberID
	exist.Attempts = patch.Attempts
	exist.Status = patch.Status
	exist.NextRetryAt = patch.NextRetryAt
	exist.LastError = patch.LastError
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateDelivery(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteDelivery 删除投递记录。
func (s *Service) DeleteDelivery(id string) error {
	return s.store.DeleteDelivery(id)
}
