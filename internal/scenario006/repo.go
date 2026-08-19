package scenario006

import "errors"

type Repo struct{ tx Tx }

func (r *Repo) Import(lines []string) (err error) {
	defer func() { err = r.tx.Commit() }()
	for _, line := range lines {
		if line == "bad" {
			return errors.New("line invalid")
		}
		r.tx.Add()
	}
	return nil
}
func (r *Repo) Rows() int       { return r.tx.rows }
func (r *Repo) Committed() bool { return r.tx.committed }
