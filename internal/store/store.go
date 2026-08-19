// Package store 定义数据访问接口与内存实现。
package store

import (
	"errors"

	"contracts/internal/model"
)

var (
	// ErrNotFound 记录不存在。
	ErrNotFound = errors.New("记录不存在")
	// ErrConflict 记录已存在或状态冲突。
	ErrConflict = errors.New("记录已存在或状态冲突")
)

// Store 聚合全部实体的数据访问方法，便于测试时替换实现。
type Store interface {
	CreateParty(e *model.Party) error
	GetParty(id string) (*model.Party, error)
	GetPartyByName(v string) (*model.Party, error)
	ListPartys() []*model.Party
	UpdateParty(e *model.Party) error
	DeleteParty(id string) error
	CreateContract(e *model.Contract) error
	GetContract(id string) (*model.Contract, error)
	GetContractByCode(v string) (*model.Contract, error)
	ListContracts() []*model.Contract
	UpdateContract(e *model.Contract) error
	DeleteContract(id string) error
	CreateAttachment(e *model.Attachment) error
	GetAttachment(id string) (*model.Attachment, error)
	ListAttachments() []*model.Attachment
	UpdateAttachment(e *model.Attachment) error
	DeleteAttachment(id string) error
	CreateApproval(e *model.Approval) error
	GetApproval(id string) (*model.Approval, error)
	ListApprovals() []*model.Approval
	UpdateApproval(e *model.Approval) error
	DeleteApproval(id string) error
	CreateMilestone(e *model.Milestone) error
	GetMilestone(id string) (*model.Milestone, error)
	ListMilestones() []*model.Milestone
	UpdateMilestone(e *model.Milestone) error
	DeleteMilestone(id string) error
}
