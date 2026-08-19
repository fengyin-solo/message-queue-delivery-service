package service

import (
	"fmt"
	"time"

	"mq/internal/model"
	"mq/pkg/idgen"
)

const maxDeliveryAttempts = 3

// ProduceMessage 生产消息到主题。
func (s *Service) ProduceMessage(topicID, key, payload string) (*model.Message, error) {
	topic, err := s.store.GetTopic(topicID)
	if err != nil {
		return nil, err
	}
	if topic.Status != "active" {
		return nil, model.NewValidationError("topic", "主题已停用")
	}
	msg := &model.Message{
		ID:        idgen.Hex(),
		TopicID:   topicID,
		Key:       key,
		Payload:   payload,
		Status:    "produced",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := s.store.CreateMessage(msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// DeliverMessage 向订阅者投递消息，创建投递记录。
func (s *Service) DeliverMessage(messageID, subscriberID string) (*model.Delivery, error) {
	msg, err := s.store.GetMessage(messageID)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetSubscriber(subscriberID); err != nil {
		return nil, err
	}
	d := &model.Delivery{
		ID:           idgen.Hex(),
		MessageID:    messageID,
		SubscriberID: subscriberID,
		Attempts:     1,
		Status:       "delivered",
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}
	if err := s.store.CreateDelivery(d); err != nil {
		return nil, err
	}
	msg.Status = "delivered"
	msg.UpdatedAt = time.Now()
	if err := s.store.UpdateMessage(msg); err != nil {
		return nil, err
	}
	return d, nil
}

// AckMessage 确认消息消费完成。
func (s *Service) AckMessage(messageID string) (*model.Message, error) {
	msg, err := s.store.GetMessage(messageID)
	if err != nil {
		return nil, err
	}
	msg.Status = "acknowledged"
	msg.UpdatedAt = time.Now()
	if err := s.store.UpdateMessage(msg); err != nil {
		return nil, err
	}
	return msg, nil
}

// RetryDelivery 投递失败重试，超过最大次数转入死信队列。
func (s *Service) RetryDelivery(deliveryID, lastError string) (*model.Delivery, error) {
	d, err := s.store.GetDelivery(deliveryID)
	if err != nil {
		return nil, err
	}
	if d.Status == "failed" {
		return d, nil
	}
	d.Attempts++
	d.LastError = lastError
	d.UpdatedAt = time.Now()
	if d.Attempts >= maxDeliveryAttempts {
		d.Status = "failed"
		if err := s.store.UpdateDelivery(d); err != nil {
			return nil, err
		}
		dl := &model.DeadLetter{
			ID:         idgen.Hex(),
			MessageID:  d.MessageID,
			Reason:     fmt.Sprintf("投递失败超过 %d 次: %s", maxDeliveryAttempts, lastError),
			EnqueuedAt: time.Now().Format(time.RFC3339),
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		}
		if err := s.store.CreateDeadLetter(dl); err != nil {
			return nil, err
		}
		if msg, err := s.store.GetMessage(d.MessageID); err == nil {
			msg.Status = "dead"
			msg.UpdatedAt = time.Now()
			_ = s.store.UpdateMessage(msg)
		}
		return d, nil
	}
	d.Status = "pending"
	d.NextRetryAt = time.Now().Add(5 * time.Second).Format(time.RFC3339)
	if err := s.store.UpdateDelivery(d); err != nil {
		return nil, err
	}
	return d, nil
}

// TopicStats 主题消息统计。
type TopicStats struct {
	Total        int `json:"total"`
	Produced     int `json:"produced"`
	Delivered    int `json:"delivered"`
	Acknowledged int `json:"acknowledged"`
	Dead         int `json:"dead"`
}

func (s *Service) TopicStats(topicID string) (*TopicStats, error) {
	if _, err := s.store.GetTopic(topicID); err != nil {
		return nil, err
	}
	st := &TopicStats{}
	for _, m := range s.store.ListMessages() {
		if m.TopicID != topicID {
			continue
		}
		st.Total++
		switch m.Status {
		case "produced":
			st.Produced++
		case "delivered":
			st.Delivered++
		case "acknowledged":
			st.Acknowledged++
		case "dead":
			st.Dead++
		}
	}
	return st, nil
}

// AdvanceGroupOffset 推进消费组位点。
func (s *Service) AdvanceGroupOffset(groupID string, offset int64) (*model.ConsumerGroup, error) {
	g, err := s.store.GetConsumerGroup(groupID)
	if err != nil {
		return nil, err
	}
	if offset < g.Offset {
		return nil, model.NewValidationError("offset", "位点不能回退")
	}
	g.Offset = offset
	g.UpdatedAt = time.Now()
	if err := s.store.UpdateConsumerGroup(g); err != nil {
		return nil, err
	}
	return g, nil
}
