package model

import (
	"strings"
	"time"
)

// Subscriber 订阅者领域模型。
type Subscriber struct {
	ID        string    `json:"id"`
	TopicID   string    `json:"topic_id"`
	Name      string    `json:"name"`
	Endpoint  string    `json:"endpoint"`
	Filter    string    `json:"filter"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Subscriber) Validate() error {
	e.TopicID = strings.TrimSpace(e.TopicID)
	if e.TopicID == "" {
		return NewValidationError("topic_id", "主题ID不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "订阅者名称不能为空")
	}
	e.Endpoint = strings.TrimSpace(e.Endpoint)
	if e.Endpoint == "" {
		return NewValidationError("endpoint", "回调地址不能为空")
	}
	e.Filter = strings.TrimSpace(e.Filter)
	return nil
}

// SubscriberFilter 查询过滤条件。
type SubscriberFilter struct {
	TopicID string
	Name    string
}

// Match 判断实体是否命中过滤条件。
func (f SubscriberFilter) Match(e *Subscriber) bool {
	if f.TopicID != "" && e.TopicID != f.TopicID {
		return false
	}
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	return true
}
