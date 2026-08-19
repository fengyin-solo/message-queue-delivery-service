package store

import (
	"sync"

	"mq/internal/model"
)

// MemoryStore 内存数据存储实现。
type MemoryStore struct {
	mu sync.RWMutex
	topic map[string]*model.Topic
	message map[string]*model.Message
	subscriber map[string]*model.Subscriber
	consumergroup map[string]*model.ConsumerGroup
	delivery map[string]*model.Delivery
	deadletter map[string]*model.DeadLetter
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		topic: make(map[string]*model.Topic),
		message: make(map[string]*model.Message),
		subscriber: make(map[string]*model.Subscriber),
		consumergroup: make(map[string]*model.ConsumerGroup),
		delivery: make(map[string]*model.Delivery),
		deadletter: make(map[string]*model.DeadLetter),
	}
}

var _ Store = (*MemoryStore)(nil)
