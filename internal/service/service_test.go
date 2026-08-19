package service

import (
	"testing"

	"mq/internal/config"
	"mq/internal/model"
	"mq/internal/store"
	"mq/pkg/logger"
)

func newTestService() *Service {
	cfg := &config.Config{MaxPageSize: 100}
	log := logger.NewLevel(logger.LevelError)
	return New(store.NewMemoryStore(), log, cfg)
}

func TestService_Topic(t *testing.T) {
	s := newTestService()
	created, err := s.CreateTopic(model.Topic{Name: "test", Partitions: 10, Retention: 10, Status: "active"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetTopic(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListTopics(model.TopicFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateTopic(created.ID, model.Topic{Name: "test", Partitions: 10, Retention: 10, Status: "active"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteTopic(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetTopic(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Message(t *testing.T) {
	s := newTestService()
	created, err := s.CreateMessage(model.Message{TopicID: "test", Key: "test", Payload: "test", Status: "produced"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetMessage(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListMessages(model.MessageFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateMessage(created.ID, model.Message{TopicID: "test", Key: "test", Payload: "test", Status: "produced"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteMessage(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetMessage(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Subscriber(t *testing.T) {
	s := newTestService()
	created, err := s.CreateSubscriber(model.Subscriber{TopicID: "test", Name: "test", Endpoint: "test", Filter: "test"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetSubscriber(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListSubscribers(model.SubscriberFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateSubscriber(created.ID, model.Subscriber{TopicID: "test", Name: "test", Endpoint: "test", Filter: "test"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteSubscriber(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetSubscriber(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_ConsumerGroup(t *testing.T) {
	s := newTestService()
	created, err := s.CreateConsumerGroup(model.ConsumerGroup{TopicID: "test", Name: "test", Offset: 1000, Members: []string{"a", "b"}})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetConsumerGroup(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListConsumerGroups(model.ConsumerGroupFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateConsumerGroup(created.ID, model.ConsumerGroup{TopicID: "test", Name: "test", Offset: 1000, Members: []string{"a", "b"}})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteConsumerGroup(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetConsumerGroup(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_Delivery(t *testing.T) {
	s := newTestService()
	created, err := s.CreateDelivery(model.Delivery{MessageID: "test", SubscriberID: "test", Attempts: 10, Status: "pending", NextRetryAt: "test", LastError: "test"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetDelivery(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListDeliverys(model.DeliveryFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateDelivery(created.ID, model.Delivery{MessageID: "test", SubscriberID: "test", Attempts: 10, Status: "pending", NextRetryAt: "test", LastError: "test"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteDelivery(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetDelivery(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
func TestService_DeadLetter(t *testing.T) {
	s := newTestService()
	created, err := s.CreateDeadLetter(model.DeadLetter{MessageID: "test", Reason: "test", EnqueuedAt: "test"})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expect id")
	}
	if _, err := s.GetDeadLetter(created.ID); err != nil {
		t.Fatalf("get: %v", err)
	}
	items, total, err := s.ListDeadLetters(model.DeadLetterFilter{}, 1, 10)
	if err != nil || total != 1 || len(items) != 1 {
		t.Fatalf("list: items=%d total=%d err=%v", len(items), total, err)
	}
	updated, err := s.UpdateDeadLetter(created.ID, model.DeadLetter{MessageID: "test", Reason: "test", EnqueuedAt: "test"})
	if err != nil {
		t.Fatalf("update: %v", err)
	}
	_ = updated
	if err := s.DeleteDeadLetter(created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := s.GetDeadLetter(created.ID); err != store.ErrNotFound {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
