package service

import (
	"sort"
	"time"

	"contracts/internal/model"
	"contracts/pkg/idgen"
)

// CreateAttachment 创建附件。
func (s *Service) CreateAttachment(input model.Attachment) (*model.Attachment, error) {
	if err := input.Validate(); err != nil {
		return nil, err
	}
	input.ID = idgen.Hex()
	now := time.Now()
	input.CreatedAt = now
	input.UpdatedAt = now
	e := &model.Attachment{
		ID:         input.ID,
		ContractID: input.ContractID,
		Name:       input.Name,
		FileType:   input.FileType,
		Size:       input.Size,
		URL:        input.URL,
		CreatedAt:  input.CreatedAt,
		UpdatedAt:  input.UpdatedAt,
	}
	if err := s.store.CreateAttachment(e); err != nil {
		return nil, err
	}
	return e, nil
}

// ListAttachments 分页查询附件。
func (s *Service) ListAttachments(filter model.AttachmentFilter, page, size int) ([]*model.Attachment, int, error) {
	all := s.store.ListAttachments()
	matched := make([]*model.Attachment, 0, len(all))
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
		return []*model.Attachment{}, total, nil
	}
	end := start + size
	if end > total {
		end = total
	}
	return matched[start:end], total, nil
}

// GetAttachment 按 ID 查询附件。
func (s *Service) GetAttachment(id string) (*model.Attachment, error) {
	return s.store.GetAttachment(id)
}

// UpdateAttachment 更新附件可编辑字段。
func (s *Service) UpdateAttachment(id string, patch model.Attachment) (*model.Attachment, error) {
	exist, err := s.store.GetAttachment(id)
	if err != nil {
		return nil, err
	}
	exist.ContractID = patch.ContractID
	exist.Name = patch.Name
	exist.FileType = patch.FileType
	exist.Size = patch.Size
	exist.URL = patch.URL
	exist.UpdatedAt = time.Now()
	if err := exist.Validate(); err != nil {
		return nil, err
	}
	if err := s.store.UpdateAttachment(exist); err != nil {
		return nil, err
	}
	return exist, nil
}

// DeleteAttachment 删除附件。
func (s *Service) DeleteAttachment(id string) error {
	return s.store.DeleteAttachment(id)
}
