package scenario004

type Cache struct{ list Task }

func (c *Cache) Write(t Task) {
	// List mirrors the store's version guard: a stale callback may not
	// regress the list to an older version.
	if t.Version < c.list.Version {
		return
	}
	c.list = t
}
func (c *Cache) List() Task { return c.list }
