package scenario006

type Service struct {
	repo  *Repo
	audit *Audit
}

func NewService() *Service { return &Service{repo: &Repo{}, audit: &Audit{}} }
func (s *Service) Run(lines []string) error {
	err := s.repo.Import(lines)
	if err == nil {
		s.audit.Success()
	}
	return err
}
func (s *Service) Rows() int       { return s.repo.Rows() }
func (s *Service) Committed() bool { return s.repo.Committed() }
