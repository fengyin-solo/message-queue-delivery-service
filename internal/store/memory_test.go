package store

import (
	"testing"

	"mq/internal/model"
)

func TestMemoryStore_Topic(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Topic{ID: "id1", Name: "test", Partitions: 10, Retention: 10, Status: "active",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateTopic(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetTopic("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetTopic("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListTopics()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetTopic("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateTopic(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateTopic(&model.Topic{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteTopic("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetTopic("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Topic_Unique(t *testing.T) {
	s := NewMemoryStore()
	a := &model.Topic{ID: "a", Name: "test", Partitions: 10, Retention: 10, Status: "active",}
	b := &model.Topic{ID: "b", Name: "test", Partitions: 10, Retention: 10, Status: "active",}
	if err := s.CreateTopic(a); err != nil {
		t.Fatalf("create a: %v", err)
	}
	if err := s.CreateTopic(b); err != ErrConflict {
		t.Fatalf("want ErrConflict, got %v", err)
	}
}
func TestMemoryStore_Message(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Message{ID: "id1", TopicID: "test", Key: "test", Payload: "test", Status: "produced",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateMessage(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetMessage("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetMessage("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListMessages()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetMessage("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateMessage(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateMessage(&model.Message{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteMessage("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetMessage("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Subscriber(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Subscriber{ID: "id1", TopicID: "test", Name: "test", Endpoint: "test", Filter: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateSubscriber(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetSubscriber("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetSubscriber("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListSubscribers()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetSubscriber("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateSubscriber(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateSubscriber(&model.Subscriber{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteSubscriber("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetSubscriber("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_ConsumerGroup(t *testing.T) {
	s := NewMemoryStore()
	e := &model.ConsumerGroup{ID: "id1", TopicID: "test", Name: "test", Offset: 1000, Members: []string{"a", "b"},}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateConsumerGroup(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetConsumerGroup("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetConsumerGroup("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListConsumerGroups()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetConsumerGroup("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateConsumerGroup(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateConsumerGroup(&model.ConsumerGroup{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteConsumerGroup("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetConsumerGroup("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_Delivery(t *testing.T) {
	s := NewMemoryStore()
	e := &model.Delivery{ID: "id1", MessageID: "test", SubscriberID: "test", Attempts: 10, Status: "pending", NextRetryAt: "test", LastError: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateDelivery(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetDelivery("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetDelivery("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListDeliverys()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetDelivery("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateDelivery(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateDelivery(&model.Delivery{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteDelivery("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetDelivery("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
func TestMemoryStore_DeadLetter(t *testing.T) {
	s := NewMemoryStore()
	e := &model.DeadLetter{ID: "id1", MessageID: "test", Reason: "test", EnqueuedAt: "test",}

	t.Run("CreateAndGet", func(t *testing.T) {
		if err := s.CreateDeadLetter(e); err != nil {
			t.Fatalf("create: %v", err)
		}
		got, err := s.GetDeadLetter("id1")
		if err != nil || got.ID != "id1" {
			t.Fatalf("get: got=%v err=%v", got, err)
		}
	})
	t.Run("GetMissing", func(t *testing.T) {
		if _, err := s.GetDeadLetter("nope"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("List", func(t *testing.T) {
		if n := len(s.ListDeadLetters()); n != 1 {
			t.Fatalf("want 1, got %d", n)
		}
	})
	t.Run("Update", func(t *testing.T) {
		got, _ := s.GetDeadLetter("id1")
		got.UpdatedAt = got.UpdatedAt.Add(1)
		if err := s.UpdateDeadLetter(got); err != nil {
			t.Fatalf("update: %v", err)
		}
	})
	t.Run("UpdateMissing", func(t *testing.T) {
		if err := s.UpdateDeadLetter(&model.DeadLetter{ID: "nope"}); err != ErrNotFound {
			t.Fatalf("want ErrNotFound, got %v", err)
		}
	})
	t.Run("Delete", func(t *testing.T) {
		if err := s.DeleteDeadLetter("id1"); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := s.GetDeadLetter("id1"); err != ErrNotFound {
			t.Fatalf("want ErrNotFound after delete, got %v", err)
		}
	})
}
