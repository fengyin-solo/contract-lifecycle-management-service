package scenario002

import "context"

type Request struct {
	Code  string
	Steps int
}
type Response struct {
	Code  string
	Calls int
}
type ctxBox struct{ ctx context.Context }

func (b *ctxBox) remember(ctx context.Context) {
	if b.ctx != nil {
		return
	}
	b.ctx = ctx
}
func (b *ctxBox) current(context.Context) context.Context {
	if b.ctx != nil {
		return b.ctx
	}
	return context.Background()
}
