package model

import (
	"strings"
	"time"
)

// Approval 审批领域模型。
type Approval struct {
	ID         string    `json:"id"`
	ContractID string    `json:"contract_id"`
	Approver   string    `json:"approver"`
	Comment    string    `json:"comment"`
	Action     string    `json:"action"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Approval) Validate() error {
	e.ContractID = strings.TrimSpace(e.ContractID)
	if e.ContractID == "" {
		return NewValidationError("contract_id", "合同ID不能为空")
	}
	e.Approver = strings.TrimSpace(e.Approver)
	if e.Approver == "" {
		return NewValidationError("approver", "审批人不能为空")
	}
	e.Comment = strings.TrimSpace(e.Comment)
	e.Action = strings.TrimSpace(e.Action)
	if e.Action == "" {
		return NewValidationError("action", "审批动作不能为空")
	}
	if e.Action != "approve" && e.Action != "reject" {
		return NewValidationError("action", "审批动作取值不合法")
	}
	return nil
}

// ApprovalFilter 查询过滤条件。
type ApprovalFilter struct {
	ContractID string
}

// Match 判断实体是否命中过滤条件。
func (f ApprovalFilter) Match(e *Approval) bool {
	if f.ContractID != "" && e.ContractID != f.ContractID {
		return false
	}
	return true
}
