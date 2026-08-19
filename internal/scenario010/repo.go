package scenario010

import "errors"

type Repo struct {
	fail    bool
	commits int
}

func (r *Repo) Commit() error {
	r.commits++
	if r.fail {
		return errors.New("commit failed")
	}
	return nil
}
