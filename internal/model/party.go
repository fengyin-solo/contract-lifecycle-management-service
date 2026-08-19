package model

import (
	"strings"
	"time"
)

// Party 签约方领域模型。
type Party struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Type       string    `json:"type"`
	CreditCode string    `json:"credit_code"`
	Contact    string    `json:"contact"`
	Phone      string    `json:"phone"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Party) Validate() error {
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "名称不能为空")
	}
	e.Type = strings.TrimSpace(e.Type)
	if e.Type == "" {
		e.Type = "company"
	}
	if e.Type != "individual" && e.Type != "company" {
		return NewValidationError("type", "类型取值不合法")
	}
	e.CreditCode = strings.TrimSpace(e.CreditCode)
	e.Contact = strings.TrimSpace(e.Contact)
	e.Phone = strings.TrimSpace(e.Phone)
	return nil
}

// PartyFilter 查询过滤条件。
type PartyFilter struct {
	Name string
	Type string
}

// Match 判断实体是否命中过滤条件。
func (f PartyFilter) Match(e *Party) bool {
	if f.Name != "" {
		k := strings.ToLower(strings.TrimSpace(f.Name))
		if k != "" && !strings.Contains(strings.ToLower(e.Name), k) {
			return false
		}
	}
	if f.Type != "" && e.Type != f.Type {
		return false
	}
	return true
}
