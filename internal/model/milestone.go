package model

import (
	"strings"
	"time"
)

// Milestone 履约节点领域模型。
type Milestone struct {
	ID         string    `json:"id"`
	ContractID string    `json:"contract_id"`
	Title      string    `json:"title"`
	DueDate    string    `json:"due_date"`
	Amount     int64     `json:"amount"`
	Status     string    `json:"status"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Milestone) Validate() error {
	e.ContractID = strings.TrimSpace(e.ContractID)
	if e.ContractID == "" {
		return NewValidationError("contract_id", "合同ID不能为空")
	}
	e.Title = strings.TrimSpace(e.Title)
	if e.Title == "" {
		return NewValidationError("title", "节点标题不能为空")
	}
	e.DueDate = strings.TrimSpace(e.DueDate)
	if e.DueDate == "" {
		return NewValidationError("due_date", "截止日期不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "节点金额(分)必须大于0")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "pending"
	}
	if e.Status != "pending" && e.Status != "done" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// MilestoneFilter 查询过滤条件。
type MilestoneFilter struct {
	ContractID string
	Status     string
}

// Match 判断实体是否命中过滤条件。
func (f MilestoneFilter) Match(e *Milestone) bool {
	if f.ContractID != "" && e.ContractID != f.ContractID {
		return false
	}
	if f.Status != "" && e.Status != f.Status {
		return false
	}
	return true
}
