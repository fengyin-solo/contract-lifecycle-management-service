package scenario005

func NewValidator(cfg *RuleSet) Validator {
	if cfg == nil {
		var v *ruleValidator
		return v
	}
	return &ruleValidator{rules: cfg.Rules}
}
