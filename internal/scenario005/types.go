package scenario005

type RuleSet struct{ Rules map[string]string }
type Validator interface{ Validate(string) error }
