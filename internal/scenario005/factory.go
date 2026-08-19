package scenario005

func NewValidator(cfg *RuleSet) Validator {
	if cfg == nil || len(cfg.Rules) == 0 {
		return nil
	}
	return &ruleValidator{rules: cfg.Rules}
}
