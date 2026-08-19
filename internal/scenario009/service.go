package scenario009

type Service struct {
	pool Pool
	log  Logger
}

func (s *Service) Handle(tenant, code string) string {
	r := s.pool.Acquire()
	Fill(r, tenant, code)
	got := r.Tenant
	s.pool.Release(r)
	s.log.Later(r)
	return got
}
func (s *Service) LastLog() string { return s.log.Last() }
