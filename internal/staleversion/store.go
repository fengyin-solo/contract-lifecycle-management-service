package scenario004

type Store struct{ task Task }

func NewStore() *Store { return &Store{} }
func (s *Store) Save(t Task) {
	if t.Version >= s.task.Version {
		s.task = t
	}
}
func (s *Store) Get() Task { return s.task }
