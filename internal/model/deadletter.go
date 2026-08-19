package model

import (
	"strings"
	"time"
)

// DeadLetter 死信领域模型。
type DeadLetter struct {
	ID         string    `json:"id"`
	MessageID  string    `json:"message_id"`
	Reason     string    `json:"reason"`
	EnqueuedAt string    `json:"enqueued_at"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *DeadLetter) Validate() error {
	e.MessageID = strings.TrimSpace(e.MessageID)
	if e.MessageID == "" {
		return NewValidationError("message_id", "消息ID不能为空")
	}
	e.Reason = strings.TrimSpace(e.Reason)
	if e.Reason == "" {
		return NewValidationError("reason", "进入死信原因不能为空")
	}
	e.EnqueuedAt = strings.TrimSpace(e.EnqueuedAt)
	return nil
}

// DeadLetterFilter 查询过滤条件。
type DeadLetterFilter struct {
	MessageID string
}

// Match 判断实体是否命中过滤条件。
func (f DeadLetterFilter) Match(e *DeadLetter) bool {
	if f.MessageID != "" && e.MessageID != f.MessageID {
		return false
	}
	return true
}
