package scenario001

// Cache holds the frozen snapshots captured at submit time.
// It stores values, not draft references, so later caller mutations
// to the original Draft objects never leak into the cached detail.
type Cache struct{ snaps []Snapshot }

func NewCache() *Cache { return &Cache{} }
func (c *Cache) Save(snaps []Snapshot) {
	c.snaps = make([]Snapshot, len(snaps))
	copy(c.snaps, snaps)
}
func (c *Cache) First() Snapshot {
	if len(c.snaps) == 0 {
		return Snapshot{}
	}
	return c.snaps[0]
}
