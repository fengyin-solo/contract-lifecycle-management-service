package scenario005

type Service struct {
	validator Validator
	rules     map[string]string
}

func NewService(cfg *RuleSet) *Service { return &Service{validator: NewValidator(cfg)} }
func (s *Service) Apply(code string) error {
	if s.validator != nil {
		if err := s.validator.Validate(code); err != nil {
			return err
		}
	}
	s.rules[code] = "ok"
	return nil
}
