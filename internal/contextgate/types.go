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
type ctxBox struct{}

func (b *ctxBox) remember(context.Context)                    {}
func (b *ctxBox) current(ctx context.Context) context.Context { return ctx }
