package scenario004

type Effects struct{ seen map[string]int }

func NewEffects() *Effects              { return &Effects{seen: map[string]int{}} }
func (e *Effects) Send(key string)      { e.seen[key]++ }
func (e *Effects) Count(key string) int { return e.seen[key] }
