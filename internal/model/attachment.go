package model

import (
	"strings"
	"time"
)

// Attachment 附件领域模型。
type Attachment struct {
	ID         string    `json:"id"`
	ContractID string    `json:"contract_id"`
	Name       string    `json:"name"`
	FileType   string    `json:"file_type"`
	Size       int64     `json:"size"`
	URL        string    `json:"url"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// Validate 校验字段合法性。
func (e *Attachment) Validate() error {
	e.ContractID = strings.TrimSpace(e.ContractID)
	if e.ContractID == "" {
		return NewValidationError("contract_id", "合同ID不能为空")
	}
	e.Name = strings.TrimSpace(e.Name)
	if e.Name == "" {
		return NewValidationError("name", "文件名不能为空")
	}
	e.FileType = strings.TrimSpace(e.FileType)
	if e.FileType != "pdf" && e.FileType != "docx" && e.FileType != "xlsx" && e.FileType != "image" {
		return NewValidationError("file_type", "文件类型取值不合法")
	}
	if e.Size < 0 {
		return NewValidationError("size", "文件大小(字节)不能为负")
	}
	e.URL = strings.TrimSpace(e.URL)
	return nil
}

// AttachmentFilter 查询过滤条件。
type AttachmentFilter struct {
	ContractID string
}

// Match 判断实体是否命中过滤条件。
func (f AttachmentFilter) Match(e *Attachment) bool {
	if f.ContractID != "" && e.ContractID != f.ContractID {
		return false
	}
	return true
}
