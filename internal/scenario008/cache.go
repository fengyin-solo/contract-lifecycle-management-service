package scenario008

type Cache struct{ m map[string]*Summary }

func NewCache() *Cache                  { return &Cache{m: map[string]*Summary{}} }
func (c *Cache) Put(s *Summary)         { c.m[s.ID] = s }
func (c *Cache) Get(id string) *Summary { return c.m[id] }
