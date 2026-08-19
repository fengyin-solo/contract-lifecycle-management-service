package scenario004

type Store struct{ task Task }

func NewStore() *Store       { return &Store{} }
func (s *Store) Save(t Task) {
	// Reject stale writes: a callback may never regress state to an older
	// version. The retry's terminal v2 must survive a late v1 from the first run.
	if t.Version < s.task.Version {
		return
	}
	s.task = t
}
func (s *Store) Get() Task { return s.task }
