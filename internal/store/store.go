// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"mq/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateTopic(e *model.Topic) error
	GetTopic(id string) (*model.Topic, error)
	GetTopicByName(v string) (*model.Topic, error)
	ListTopics() []*model.Topic
	UpdateTopic(e *model.Topic) error
	DeleteTopic(id string) error
	CreateMessage(e *model.Message) error
	GetMessage(id string) (*model.Message, error)
	ListMessages() []*model.Message
	UpdateMessage(e *model.Message) error
	DeleteMessage(id string) error
	CreateSubscriber(e *model.Subscriber) error
	GetSubscriber(id string) (*model.Subscriber, error)
	ListSubscribers() []*model.Subscriber
	UpdateSubscriber(e *model.Subscriber) error
	DeleteSubscriber(id string) error
	CreateConsumerGroup(e *model.ConsumerGroup) error
	GetConsumerGroup(id string) (*model.ConsumerGroup, error)
	ListConsumerGroups() []*model.ConsumerGroup
	UpdateConsumerGroup(e *model.ConsumerGroup) error
	DeleteConsumerGroup(id string) error
	CreateDelivery(e *model.Delivery) error
	GetDelivery(id string) (*model.Delivery, error)
	ListDeliverys() []*model.Delivery
	UpdateDelivery(e *model.Delivery) error
	DeleteDelivery(id string) error
	CreateDeadLetter(e *model.DeadLetter) error
	GetDeadLetter(id string) (*model.DeadLetter, error)
	ListDeadLetters() []*model.DeadLetter
	UpdateDeadLetter(e *model.DeadLetter) error
	DeleteDeadLetter(id string) error
}
