package store

import (
	"sync"

	"contracts/internal/model"
)

// MemoryStore 内存数据存储实现。
type MemoryStore struct {
	mu         sync.RWMutex
	party      map[string]*model.Party
	contract   map[string]*model.Contract
	attachment map[string]*model.Attachment
	approval   map[string]*model.Approval
	milestone  map[string]*model.Milestone
}

// NewMemoryStore 创建空的内存存储。
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		party:      make(map[string]*model.Party),
		contract:   make(map[string]*model.Contract),
		attachment: make(map[string]*model.Attachment),
		approval:   make(map[string]*model.Approval),
		milestone:  make(map[string]*model.Milestone),
	}
}

var _ Store = (*MemoryStore)(nil)
