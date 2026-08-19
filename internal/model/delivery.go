package model

import (
	"strings"
	"time"
)

// Delivery 投递记录领域模型。
type Delivery struct {
	ID           string    `json:"id"`
	MessageID    string    `json:"message_id"`
	SubscriberID string    `json:"subscriber_id"`
	Attempts     int       `json:"attempts"`
	Status       string    `json:"status"`
	NextRetryAt  string    `json:"next_retry_at"`
	LastError    string    `json:"last_error"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Delivery) Validate() error {
	e.MessageID = strings.TrimSpace(e.MessageID)
	if e.MessageID == "" {
		return NewValidationError("message_id", "消息ID不能为空")
	}
	e.SubscriberID = strings.TrimSpace(e.SubscriberID)
	if e.SubscriberID == "" {
		return NewValidationError("subscriber_id", "订阅者ID不能为空")
	}
	if e.Attempts < 0 {
		return NewValidationError("attempts", "投递次数不能为负")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "delivered" && e.Status != "failed" {
		return NewValidationError("status", "投递状态取值不合法")
	}
	e.NextRetryAt = strings.TrimSpace(e.NextRetryAt)
	e.LastError = strings.TrimSpace(e.LastError)
	return nil
}

// DeliveryFilter 查询过滤条件。
type DeliveryFilter struct {
	MessageID string
	Status    string
}

// Match 判断实体是否命中过滤条件。
func (f DeliveryFilter) Match(e *Delivery) bool {
	if f.MessageID != "" && e.MessageID != f.MessageID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
