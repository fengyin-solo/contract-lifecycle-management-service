package scenario004

type Effects struct {
	seen map[string]int
	sent map[string]bool
}

func NewEffects() *Effects {
	return &Effects{seen: map[string]int{}, sent: map[string]bool{}}
}
func (e *Effects) Send(key string) {
	// External notifications are idempotent per task: a duplicate dispatch
	// (e.g. retry firing twice) must not deliver a second callback.
	if e.sent[key] {
		return
	}
	e.sent[key] = true
	e.seen[key]++
}
func (e *Effects) Count(key string) int { return e.seen[key] }
