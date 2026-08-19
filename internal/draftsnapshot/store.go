package scenario001

type Store struct{ rows []*Draft }

func NewStore() *Store                  { return &Store{} }
func (s *Store) Replace(items []*Draft) { s.rows = cloneDrafts(items) }
func (s *Store) Approved() int {
	n := 0
	for _, d := range s.rows {
		if d.Status == "approved" {
			n++
		}
	}
	return n
}
