package scenario003

type Service struct {
	adapter *Adapter
	store   *Store
}

func NewService(a *Adapter) *Service { return &Service{adapter: a, store: &Store{}} }
func (s *Service) Submit() error {
	var err error
	for i := 0; i < 2; i++ {
		err = s.adapter.Charge()
		if err == nil {
			s.store.Commit(nil)
			return nil
		}
		if !IsTemporary(err) {
			return err
		}
	}
	return err
}
func (s *Service) Rows() int  { return s.store.Rows() }
func (s *Service) Calls() int { return s.adapter.Calls() }
