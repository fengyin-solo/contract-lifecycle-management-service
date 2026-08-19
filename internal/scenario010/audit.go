package scenario010

type Audit struct{ rows []string }

func (a *Audit) Record(v string) { a.rows = append(a.rows, v) }
func (a *Audit) Count() int      { return len(a.rows) }
