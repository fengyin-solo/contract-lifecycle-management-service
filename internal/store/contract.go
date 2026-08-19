package store

import (
	"contracts/internal/model"
)

func (s *MemoryStore) CreateContract(e *model.Contract) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.contract {
		if exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.contract[e.ID] = e
	return nil
}
func (s *MemoryStore) GetContract(id string) (*model.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.contract[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetContractByCode(v string) (*model.Contract, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.contract {
		if e.Code == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListContracts() []*model.Contract {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Contract, 0, len(s.contract))
	for _, e := range s.contract {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateContract(e *model.Contract) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contract[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.contract {
		if exist.ID != e.ID && exist.Code == e.Code {
			return ErrConflict
		}
	}
	s.contract[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteContract(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.contract[id]; !ok {
		return ErrNotFound
	}
	delete(s.contract, id)
	return nil
}
