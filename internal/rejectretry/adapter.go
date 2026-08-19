package scenario003

import "errors"

type Adapter struct {
	script []error
	calls  int
}

func NewAdapter(script ...error) *Adapter { return &Adapter{script: script} }
func (a *Adapter) Charge() error {
	a.calls++
	if len(a.script) == 0 {
		return nil
	}
	err := a.script[0]
	a.script = a.script[1:]
	if err == nil {
		return nil
	}
	return errors.New(err.Error())
}
func (a *Adapter) Calls() int { return a.calls }
