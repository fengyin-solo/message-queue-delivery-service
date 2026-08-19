package model

import (
	"strings"
	"time"
)

// Message 消息领域模型。
type Message struct {
	ID        string    `json:"id"`
	TopicID   string    `json:"topic_id"`
	Key       string    `json:"key"`
	Payload   string    `json:"payload"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Message) Validate() error {
	e.TopicID = strings.TrimSpace(e.TopicID)
	if e.TopicID == "" {
		return NewValidationError("topic_id", "主题ID不能为空")
	}
	e.Key = strings.TrimSpace(e.Key)
	if e.Key == "" {
		return NewValidationError("key", "消息键不能为空")
	}
	e.Payload = strings.TrimSpace(e.Payload)
	if e.Payload == "" {
		return NewValidationError("payload", "消息内容不能为空")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "produced"
	}
	if e.Status != "produced" && e.Status != "delivered" && e.Status != "acknowledged" && e.Status != "dead" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// MessageFilter 查询过滤条件。
type MessageFilter struct {
	TopicID string
	Key     string
	Status  string
}

// Match 判断实体是否命中过滤条件。
func (f MessageFilter) Match(e *Message) bool {
	if f.TopicID != "" && e.TopicID != f.TopicID {
		return false
	}
	if f.Key != "" && e.Key != f.Key {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
