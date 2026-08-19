package service

import (
	"sort"
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// CreateContract 创建合同。
func (s *Service) CreateContract(input model.Contract) (*model.Contract, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Contract{
		ID:        input.ID,
		Code:      input.Code,
		Name:      input.Name,
		PartyAID:  input.PartyAID,
		PartyBID:  input.PartyBID,
		Amount:    input.Amount,
		StartDate: input.StartDate,
		EndDate:   input.EndDate,
		Status:    input.Status,
		CreatedAt: input.CreatedAt,
		UpdatedAt: input.UpdatedAt,
	}
	if err := s.store.CreateContract(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListContracts 分页查询合同。
func (s *Service) ListContracts(filter model.ContractFilter, page, size int) ([]*model.Contract, int, error) {
	all := s.store.ListContracts()
	matched := make([]*model.Contract, 0, len(all))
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
		return []*model.Contract{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetContract 按 ID 查询合同。
func (s *Service) GetContract(id string) (*model.Contract, error) {
	return s.store.GetContract(id)
}

// UpdateContract 更新合同可编辑字段。
func (s *Service) UpdateContract(id string, patch model.Contract) (*model.Contract, error) {
	exist, err := s.store.GetContract(id)
	if err != nil {
		return nil, err
	}
	exist.Code = patch.Code
	exist.Name = patch.Name
	exist.PartyAID = patch.PartyAID
	exist.PartyBID = patch.PartyBID
	exist.Amount = patch.Amount
	exist.StartDate = patch.StartDate
	exist.EndDate = patch.EndDate
	exist.Status = patch.Status
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateContract(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteContract 删除合同。
func (s *Service) DeleteContract(id string) error {
	return s.store.DeleteContract(id)
}
