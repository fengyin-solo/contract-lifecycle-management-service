package scenario006

type Tx struct {
	committed bool
	rows      int
}

func (t *Tx) Add()          { t.rows++ }
func (t *Tx) Commit() error { t.committed = true; return nil }
func (t *Tx) Rollback()     { t.rows = 0 }
