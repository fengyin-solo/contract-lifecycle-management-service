package service

import (
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// SubmitContract 提交合同审批（draft -> pending）。
func (s *Service) SubmitContract(id string) (*model.Contract, error) {
	e, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if e.Status != "draft" {
		return nil, model.NewValidationError("status", "仅草稿状态可提交审批")
	}
	e.Status = "pending"
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(e); err != nil {
		return nil, err
	}
	return e, nil
}

// TransitionContract 按状态机规则流转合同状态。
func (s *Service) TransitionContract(id, to string) (*model.Contract, error) {
	e, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if !model.CanTransitionContract(e.Status, to) {
		return nil, model.NewValidationError("status", "合同状态流转不合法")
	}
	e.Status = to
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ReviewContract 审批合同：approve=true 通过（pending->active），否则驳回（pending->draft）。
func (s *Service) ReviewContract(id, approver, comment string, approve bool) (*model.Contract, error) {
	e, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if e.Status != "pending" {
		return nil, model.NewValidationError("status", "仅待审批状态可审批")
	}
	action := "reject"
	if approve {
		action = "approve"
		e.Status = "active"
	} else {
		e.Status = "draft"
	}
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(e); err != nil {
		return nil, err
	}
	a := &model.Approval{
		ID:         idgen.Hex(),
		ContractID: id,
		Approver:   approver,
		Comment:    comment,
		Action:     action,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
	}
	if err := s.store.CreateApproval(a); err != nil {
		return nil, err
	}
	return e, nil
}

// TerminateContract 终止合同（active -> terminated）。
func (s *Service) TerminateContract(id string) (*model.Contract, error) {
	e, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	if e.Status != "active" {
		return nil, model.NewValidationError("status", "仅履行中合同可终止")
	}
	e.Status = "terminated"
	e.UpdatedAt = time.Now()
	if err := s.store.UpdateContract(e); err != nil {
		return nil, err
	}
	return e, nil
}

// MilestoneProgress 履约节点进度统计。
type MilestoneProgress struct {
	Total       int   `json:"total"`
	Done        int   `json:"done"`
	TotalAmount int64 `json:"total_amount"`
	DoneAmount  int64 `json:"done_amount"`
	Percent     int   `json:"percent"`
}

func (s *Service) MilestoneProgress(contractID string) (*MilestoneProgress, error) {
	if _, err := s.store.GetContract(contractID); err != nil {
		return nil, err
	}
	p := &MilestoneProgress{}
	for _, m := range s.store.ListMilestones() {
		if m.ContractID != contractID {
			continue
		}
		p.Total++
		p.TotalAmount += m.Amount
		if m.Status == "done" {
			p.Done++
			p.DoneAmount += m.Amount
		}
	}
	if p.Total > 0 {
		p.Percent = int(float64(p.Done) / float64(p.Total) * 100)
	}
	return p, nil
}
