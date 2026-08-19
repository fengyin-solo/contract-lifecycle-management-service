package model

import (
	"strings"
	"time"
)

const (
	ContractStatusDraft      = "draft"
	ContractStatusPending    = "pending"
	ContractStatusActive     = "active"
	ContractStatusExpired    = "expired"
	ContractStatusTerminated = "terminated"
)

var contractTransitions = map[string]map[string]bool{
	"draft":   {"pending": true, "terminated": true},
	"pending": {"active": true, "terminated": true},
	"active":  {"expired": true, "terminated": true},
}

// CanTransitionContract 判断 合同 状态流转是否合法。
func CanTransitionContract(from, to string) bool {
	if m, ok := contractTransitions[from]; ok {
		return m[to]
	}
	return false
}

// Contract 合同领域模型。
type Contract struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	PartyAID  string    `json:"party_a_id"`
	PartyBID  string    `json:"party_b_id"`
	Amount    int64     `json:"amount"`
	StartDate string    `json:"start_date"`
	EndDate   string    `json:"end_date"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Contract) Validate() error {
	e.Code = strings.TrimSpace(e.Code)
	if e.Code == "" {
		return NewValidationError("code", "合同编号不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "合同名称不能为空")
	}
	e.PartyAID = strings.TrimSpace(e.PartyAID)
	if e.PartyAID == "" {
		return NewValidationError("party_a_id", "甲方ID不能为空")
	}
	e.PartyBID = strings.TrimSpace(e.PartyBID)
	if e.PartyBID == "" {
		return NewValidationError("party_b_id", "乙方ID不能为空")
	}
	if e.Amount <= 0 {
		return NewValidationError("amount", "合同金额(分)必须大于0")
	}
	e.StartDate = strings.TrimSpace(e.StartDate)
	if e.StartDate == "" {
		return NewValidationError("start_date", "开始日期不能为空")
	}
	e.EndDate = strings.TrimSpace(e.EndDate)
	if e.EndDate == "" {
		return NewValidationError("end_date", "结束日期不能为空")
	}
	e.Status = strings.TrimSpace(e.Status)
	if e.Status == "" {
		e.Status = "draft"
	}
	if e.Status != "draft" && e.Status != "pending" && e.Status != "active" && e.Status != "expired" && e.Status != "terminated" {
		return NewValidationError("status", "状态取值不合法")
	}
	return nil
}

// ContractFilter 查询过滤条件。
type ContractFilter struct {
	Code   string
	Name   string
	Status string
}

// Match 判断实体是否命中过滤条件。
func (f ContractFilter) Match(e *Contract) bool {
	if f.Code != "" && e.Code != f.Code {
		return false
	}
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
