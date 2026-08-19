package store

import (
	"contracts/internal/model"
)

func (s *MemoryStore) CreateApproval(e *model.Approval) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.approval[e.ID] = e
	return nil
}
func (s *MemoryStore) GetApproval(id string) (*model.Approval, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.approval[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListApprovals() []*model.Approval {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Approval, 0, len(s.approval))
	for _, e := range s.approval {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateApproval(e *model.Approval) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.approval[e.ID]; !ok {
		return ErrNotFound
	}
	s.approval[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteApproval(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.approval[id]; !ok {
		return ErrNotFound
	}
	delete(s.approval, id)
	return nil
}
