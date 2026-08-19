package scenario004

type Cache struct{ list Task }

func (c *Cache) Write(t Task) {
	if t.Version >= c.list.Version {
		c.list = t
	}
}
func (c *Cache) List() Task { return c.list }
