package scenario005

import "errors"

type ruleValidator struct{ rules map[string]string }

func (v *ruleValidator) Validate(code string) error {
	if v == nil || len(v.rules) == 0 {
		return validationError()
	}
	return nil
}
func validationError() error { return errors.New("missing approval rules") }
