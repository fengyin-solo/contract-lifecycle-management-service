package scenario009

type Req struct {
	Tenant string
	Code   string
}
type Pool struct{ one *Req }

func (p *Pool) Acquire() *Req {
	if p.one != nil {
		r := p.one
		p.one = nil
		return r
	}
	return &Req{}
}
func (p *Pool) Release(r *Req) { *r = Req{}; p.one = r }
