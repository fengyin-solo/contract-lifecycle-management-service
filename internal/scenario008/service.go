package scenario008

func Generate(c *Cache, id string) error {
	s, err := Build(id)
	if s != nil {
		c.Put(s)
	}
	return err
}
