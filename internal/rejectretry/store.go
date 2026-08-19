package scenario003

type Store struct{ rows int }

func (s *Store) Commit(err error) {
	if err == nil {
		s.rows++
	}
}
func (s *Store) Rows() int { return s.rows }
