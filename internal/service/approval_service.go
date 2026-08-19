package service

import (
	"sort"
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// CreateApproval 创建审批。
func (s *Service) CreateApproval(input model.Approval) (*model.Approval, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Approval{
		ID:         input.ID,
		ContractID: input.ContractID,
		Approver:   input.Approver,
		Comment:    input.Comment,
		Action:     input.Action,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateApproval(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListApprovals 分页查询审批。
func (s *Service) ListApprovals(filter model.ApprovalFilter, page, size int) ([]*model.Approval, int, error) {
	all := s.store.ListApprovals()
	matched := make([]*model.Approval, 0, len(all))
	for _, e := range all {
		if filter.Match(e) {
			matched = append(matched, e)
		}
	}
	sort.Slice(matched, func(i, j int) bool {
		return matched[i].CreatedAt.After(matched[j].CreatedAt)
	})
	total := len(matched)
	start := (page - 1) * size
	if start >= total {
		return []*model.Approval{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetApproval 按 ID 查询审批。
func (s *Service) GetApproval(id string) (*model.Approval, error) {
	return s.store.GetApproval(id)
}

// UpdateApproval 更新审批可编辑字段。
func (s *Service) UpdateApproval(id string, patch model.Approval) (*model.Approval, error) {
	exist, err := s.store.GetApproval(id)
	if err != nil {
		return nil, err
	}
	exist.ContractID = patch.ContractID
	exist.Approver = patch.Approver
	exist.Comment = patch.Comment
	exist.Action = patch.Action
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateApproval(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteApproval 删除审批。
func (s *Service) DeleteApproval(id string) error {
	return s.store.DeleteApproval(id)
}
