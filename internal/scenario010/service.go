package scenario010

type Service struct {
	repo  *Repo
	pub   *Publisher
	audit *Audit
}

func NewService(fail bool) *Service {
	return &Service{repo: &Repo{fail: fail}, pub: &Publisher{}, audit: &Audit{}}
}
func (s *Service) Confirm() error {
	if err := s.repo.Commit(); err != nil {
		return err
	}
	s.pub.Success()
	s.audit.Record("success")
	return nil
}
func (s *Service) EventCount() int { return s.pub.Count() }
func (s *Service) AuditCount() int { return s.audit.Count() }
