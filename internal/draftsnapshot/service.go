package scenario001

type Service struct {
	cache    *Cache
	store    *Store
	exporter *Exporter
}

func NewService() *Service {
	return &Service{cache: NewCache(), store: NewStore(), exporter: NewExporter()}
}
func (s *Service) Submit(items []*Draft) {
	s.cache.Save(items)
	s.store.Replace(items)
	s.exporter.Queue(items)
}
func (s *Service) Result() Result {
	return Result{Detail: s.cache.First(), Exported: s.exporter.Flush(), Approved: s.store.Approved()}
}
