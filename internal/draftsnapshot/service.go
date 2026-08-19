package scenario001

type Service struct {
	cache    *Cache
	store    *Store
	exporter *Exporter
}

func NewService() *Service {
	return &Service{cache: NewCache(), store: NewStore(), exporter: NewExporter()}
}

// Submit freezes the submitted drafts into value snapshots right here, at the
// submit boundary. The cache, store and exporter all receive these frozen
// snapshots, so any later mutation the caller makes to the original Draft
// objects can never reach the submitted result (detail / export / approvals).
func (s *Service) Submit(items []*Draft) {
	snaps := make([]Snapshot, len(items))
	for i, d := range items {
		snaps[i] = snapshot(d)
	}
	s.cache.Save(snaps)
	s.store.Replace(snaps)
	s.exporter.Queue(snaps)
}
func (s *Service) Result() Result {
	return Result{Detail: s.cache.First(), Exported: s.exporter.Flush(), Approved: s.store.Approved()}
}
