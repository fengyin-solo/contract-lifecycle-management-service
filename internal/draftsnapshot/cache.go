package scenario001

type Cache struct{ drafts []*Draft }

func NewCache() *Cache               { return &Cache{} }
func (c *Cache) Save(items []*Draft) { c.drafts = cloneDrafts(items) }
func (c *Cache) First() Snapshot {
	if len(c.drafts) == 0 {
		return Snapshot{}
	}
	return snapshot(c.drafts[0])
}
