package store

import (
	"contracts/internal/model"
)

func (s *MemoryStore) CreateParty(e *model.Party) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, exist := range s.party {
		if exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.party[e.ID] = e
	return nil
}
func (s *MemoryStore) GetParty(id string) (*model.Party, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.party[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) GetPartyByName(v string) (*model.Party, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, e := range s.party {
		if e.Name == v {
			return e, nil
		}
	}
	return nil, ErrNotFound
}
func (s *MemoryStore) ListPartys() []*model.Party {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Party, 0, len(s.party))
	for _, e := range s.party {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateParty(e *model.Party) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.party[e.ID]; !ok {
		return ErrNotFound
	}
	for _, exist := range s.party {
		if exist.ID != e.ID && exist.Name == e.Name {
			return ErrConflict
		}
	}
	s.party[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteParty(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.party[id]; !ok {
		return ErrNotFound
	}
	delete(s.party, id)
	return nil
}
