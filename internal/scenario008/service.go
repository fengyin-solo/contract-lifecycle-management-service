package scenario008

func Generate(c *Cache, id string) error {
	s, err := Build(id)
	if err != nil {
		return err
	}
	c.Put(s)
	return nil
}
