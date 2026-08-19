package scenario003

type Store struct {
	rows     int
	rejected int
}

func (s *Store) Commit(err error) {
	if err == nil {
		s.rows++
		return
	}
	s.rejected++
}
func (s *Store) Rows() int { return s.rows }
func (s *Store) Rejected() int {
	return s.rejected
}
