package scenario006

import "errors"

type Repo struct{ tx Tx }

func (r *Repo) Import(lines []string) (err error) {
	for _, line := range lines {
		if line == "bad" {
			r.tx.Rollback()
			return errors.New("line invalid")
		}
		r.tx.Add()
	}
	return r.tx.Commit()
}
func (r *Repo) Rows() int       { return r.tx.rows }
func (r *Repo) Committed() bool { return r.tx.committed }
