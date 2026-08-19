package scenario006

type Audit struct{ status string }

func (a *Audit) Success()       { a.status = "success" }
func (a *Audit) Status() string { return a.status }
