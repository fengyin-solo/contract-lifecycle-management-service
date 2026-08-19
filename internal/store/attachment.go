package store

import (
	"contracts/internal/model"
)

func (s *MemoryStore) CreateAttachment(e *model.Attachment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.attachment[e.ID] = e
	return nil
}
func (s *MemoryStore) GetAttachment(id string) (*model.Attachment, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	e, ok := s.attachment[id]
	if !ok {
		return nil, ErrNotFound
	}
	return e, nil
}
func (s *MemoryStore) ListAttachments() []*model.Attachment {
	s.mu.RLock()
	defer s.mu.RUnlock()
	list := make([]*model.Attachment, 0, len(s.attachment))
	for _, e := range s.attachment {
		list = append(list, e)
	}
	return list
}
func (s *MemoryStore) UpdateAttachment(e *model.Attachment) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attachment[e.ID]; !ok {
		return ErrNotFound
	}
	s.attachment[e.ID] = e
	return nil
}
func (s *MemoryStore) DeleteAttachment(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.attachment[id]; !ok {
		return ErrNotFound
	}
	delete(s.attachment, id)
	return nil
}
