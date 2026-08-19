package scenario004

type Cache struct{ list Task }

func (c *Cache) Write(t Task) { c.list = t }
func (c *Cache) List() Task   { return c.list }
