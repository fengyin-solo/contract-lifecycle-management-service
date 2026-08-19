package scenario010

type Publisher struct{ events []string }

func (p *Publisher) Success()   { p.events = append(p.events, "success") }
func (p *Publisher) Count() int { return len(p.events) }
