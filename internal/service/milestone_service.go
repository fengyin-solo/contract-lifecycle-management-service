package service

import (
	"sort"
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// CreateMilestone 创建履约节点。
func (s *Service) CreateMilestone(input model.Milestone) (*model.Milestone, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Milestone{
		ID:         input.ID,
		ContractID: input.ContractID,
		Title:      input.Title,
		DueDate:    input.DueDate,
		Amount:     input.Amount,
		Status:     input.Status,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateMilestone(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListMilestones 分页查询履约节点。
func (s *Service) ListMilestones(filter model.MilestoneFilter, page, size int) ([]*model.Milestone, int, error) {
	all := s.store.ListMilestones()
	matched := make([]*model.Milestone, 0, len(all))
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
		return []*model.Milestone{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetMilestone 按 ID 查询履约节点。
func (s *Service) GetMilestone(id string) (*model.Milestone, error) {
	return s.store.GetMilestone(id)
}

// UpdateMilestone 更新履约节点可编辑字段。
func (s *Service) UpdateMilestone(id string, patch model.Milestone) (*model.Milestone, error) {
	exist, err := s.store.GetMilestone(id)
	if err != nil {
		return nil, err
	}
	exist.ContractID = patch.ContractID
	exist.Title = patch.Title
	exist.DueDate = patch.DueDate
	exist.Amount = patch.Amount
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateMilestone(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteMilestone 删除履约节点。
func (s *Service) DeleteMilestone(id string) error {
	return s.store.DeleteMilestone(id)
}
