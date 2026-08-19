package model

import (
	"strings"
	"time"
)

// Topic 主题领域模型。
type Topic struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Partitions int       `json:"partitions"`
	Retention  int       `json:"retention"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Topic) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "主题名称不能为空")
	}
	if e.Partitions <= 0 {
		return NewValidationError("partitions", "分区数必须大于0")
	}
	if e.Retention <= 0 {
		return NewValidationError("retention", "消息保留时长(秒)必须大于0")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "active"
	}
	if e.Status != "active" && e.Status != "disabled" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// TopicFilter 查询过滤条件。
type TopicFilter struct {
	Name   string
	Status string
}

// Match 判断实体是否命中过滤条件。
func (f TopicFilter) Match(e *Topic) bool {
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
