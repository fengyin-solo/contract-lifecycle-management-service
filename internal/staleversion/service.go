package scenario004

type Service struct {
	store   *Store
	effects *Effects
	cache   *Cache
	stale   []Event
}

func NewService() *Service {
	return &Service{store: NewStore(), effects: NewEffects(), cache: &Cache{}}
}
func (s *Service) Start(id string) {
	t := Task{ID: id, Status: "running", Version: 1}
	s.store.Save(t)
	s.cache.Write(t)
	s.stale = append(s.stale, Event{ID: id, Version: 1, Status: "running"})
}
func (s *Service) RetrySuccess(id string) {
	t := Task{ID: id, Status: "succeeded", Version: 2}
	s.effects.Send(id)
	s.effects.Send(id)
	s.store.Save(t)
	s.cache.Write(t)
}
func (s *Service) FireStale() {
	for _, e := range s.stale {
		t := Task{ID: e.ID, Status: e.Status, Version: e.Version}
		s.store.Save(t)
		s.cache.Write(t)
	}
}
func (s *Service) Detail() Task              { return s.store.Get() }
func (s *Service) List() Task                { return s.cache.List() }
func (s *Service) EffectCount(id string) int { return s.effects.Count(id) }
