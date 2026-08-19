package model

import (
	"strings"
	"time"
)

// ConsumerGroup 消费组领域模型。
type ConsumerGroup struct {
	ID        string    `json:"id"`
	TopicID   string    `json:"topic_id"`
	Name      string    `json:"name"`
	Offset    int64     `json:"offset"`
	Members   []string  `json:"members"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *ConsumerGroup) Validate() error {
	e.TopicID = strings.TrimSpace(e.TopicID)
	if e.TopicID == "" {
		return NewValidationError("topic_id", "主题ID不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "消费组名称不能为空")
	}
	if e.Offset < 0 {
		return NewValidationError("offset", "消费位点不能为负")
	}
	return nil
}

// ConsumerGroupFilter 查询过滤条件。
type ConsumerGroupFilter struct {
	TopicID string
	Name    string
}

// Match 判断实体是否命中过滤条件。
func (f ConsumerGroupFilter) Match(e *ConsumerGroup) bool {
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
