package store

import (
	"contracts/internal/model"
)

func (s *MemoryStore) CreateMilestone(e *model.Milestone) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.milestone[e.ID] = e
	return nil
}
func (s *MemoryStore) GetMilestone(id string) (*model.Milestone, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.milestone[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListMilestones() []*model.Milestone {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Milestone, 0, len(s.milestone))
	for _, e := range s.milestone {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateMilestone(e *model.Milestone) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.milestone[e.ID]; !ok {
		return ErrNotFound
	}
	s.milestone[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteMilestone(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.milestone[id]; !ok {
		return ErrNotFound
	}
	delete(s.milestone, id)
	return nil
}
