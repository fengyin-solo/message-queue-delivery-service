package service

import (
	"testing"

	"mq/internal/model"
)

func TestService_MQ_ProduceDeliverAck(t *testing.T) {
	s := newTestService()
	topic, _ := s.CreateTopic(model.Topic{Name: "orders", Partitions: 4, Retention: 3600})
	sub, _ := s.CreateSubscriber(model.Subscriber{TopicID: topic.ID, Name: "consumer-1", Endpoint: "http://x/cb"})
	msg, err := s.ProduceMessage(topic.ID, "k1", "hello")
	if err != nil {
		t.Fatalf("produce: %v", err)
	}
	if _, err := s.DeliverMessage(msg.ID, sub.ID); err != nil {
		t.Fatalf("deliver: %v", err)
	}
	if _, err := s.AckMessage(msg.ID); err != nil {
		t.Fatalf("ack: %v", err)
	}
	got, _ := s.GetMessage(msg.ID)
	if got.Status != "acknowledged" {
		t.Fatalf("want acknowledged, got %s", got.Status)
	}
}

func TestService_MQ_RetryToDeadLetter(t *testing.T) {
	s := newTestService()
	topic, _ := s.CreateTopic(model.Topic{Name: "logs", Partitions: 2, Retention: 60})
	sub, _ := s.CreateSubscriber(model.Subscriber{TopicID: topic.ID, Name: "c", Endpoint: "http://x"})
	msg, _ := s.ProduceMessage(topic.ID, "k", "p")
	d, _ := s.DeliverMessage(msg.ID, sub.ID)
	for i := 0; i < maxDeliveryAttempts; i++ {
		if _, err := s.RetryDelivery(d.ID, "timeout"); err != nil {
			t.Fatalf("retry %d: %v", i, err)
		}
	}
	dl, _, _ := s.ListDeadLetters(model.DeadLetterFilter{MessageID: msg.ID}, 1, 10)
	if len(dl) != 1 {
		t.Fatalf("expect 1 dead letter, got %d", len(dl))
	}
	got, _ := s.GetMessage(msg.ID)
	if got.Status != "dead" {
		t.Fatalf("want dead, got %s", got.Status)
	}
}

func TestService_TopicStats(t *testing.T) {
	s := newTestService()
	topic, _ := s.CreateTopic(model.Topic{Name: "stats", Partitions: 1, Retention: 60})
	_, _ = s.ProduceMessage(topic.ID, "a", "1")
	_, _ = s.ProduceMessage(topic.ID, "b", "2")
	st, err := s.TopicStats(topic.ID)
	if err != nil {
		t.Fatalf("stats: %v", err)
	}
	if st.Total != 2 || st.Produced != 2 {
		t.Fatalf("unexpected stats: %+v", st)
	}
}
