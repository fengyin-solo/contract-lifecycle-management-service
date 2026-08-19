package scenario002

import "context"

type Store struct {
	box   ctxBox
	saved []string
}

func NewStore() *Store                                       { return &Store{} }
func (s *Store) Start(ctx context.Context)                   { s.box.remember(ctx) }
func (s *Store) Context(ctx context.Context) context.Context { return s.box.current(ctx) }
func (s *Store) Save(code string)                            { s.saved = append(s.saved, code) }
