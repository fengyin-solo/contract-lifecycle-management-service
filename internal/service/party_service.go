package service

import (
	"sort"
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// CreateParty 创建签约方。
func (s *Service) CreateParty(input model.Party) (*model.Party, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Party{
		ID:         input.ID,
		Name:       input.Name,
		Type:       input.Type,
		CreditCode: input.CreditCode,
		Contact:    input.Contact,
		Phone:      input.Phone,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateParty(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListPartys 分页查询签约方。
func (s *Service) ListPartys(filter model.PartyFilter, page, size int) ([]*model.Party, int, error) {
	all := s.store.ListPartys()
	matched := make([]*model.Party, 0, len(all))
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
		return []*model.Party{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetParty 按 ID 查询签约方。
func (s *Service) GetParty(id string) (*model.Party, error) {
	return s.store.GetParty(id)
}

// UpdateParty 更新签约方可编辑字段。
func (s *Service) UpdateParty(id string, patch model.Party) (*model.Party, error) {
	exist, err := s.store.GetParty(id)
	if err != nil {
		return nil, err
	}
	exist.Name = patch.Name
	exist.Type = patch.Type
	exist.CreditCode = patch.CreditCode
	exist.Contact = patch.Contact
	exist.Phone = patch.Phone
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateParty(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteParty 删除签约方。
func (s *Service) DeleteParty(id string) error {
	return s.store.DeleteParty(id)
}
