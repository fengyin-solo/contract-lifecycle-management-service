package scenario004

type Store struct{ task Task }

func NewStore() *Store       { return &Store{} }
func (s *Store) Save(t Task) { s.task = t }
func (s *Store) Get() Task   { return s.task }
