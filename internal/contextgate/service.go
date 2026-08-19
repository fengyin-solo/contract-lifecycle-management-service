package scenario002

import "context"

type Service struct {
	store  *Store
	worker *Worker
	client *Client
}

func NewService() *Service {
	c := &Client{}
	return &Service{store: NewStore(), worker: NewWorker(c), client: c}
}
func (s *Service) Process(ctx context.Context, req Request) (Response, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	s.store.Start(ctx)
	used := s.store.Context(ctx)
	if err := s.worker.Run(used, req); err != nil {
		return Response{}, err
	}
	s.store.Save(req.Code)
	return Response{Code: req.Code, Calls: s.client.Calls()}, nil
}
