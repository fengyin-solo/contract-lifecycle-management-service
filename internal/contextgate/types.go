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

// ctxBox 仅做透传，绝不在请求之间缓存 context。
// 之前的实现把首个请求的 ctx 永久记住，导致被取消的 ctx
// 污染后续所有请求；现在每次都用本次请求传入的 ctx。
type ctxBox struct{}

func (b *ctxBox) remember(ctx context.Context)  {}
func (b *ctxBox) current(ctx context.Context) context.Context { return ctx }
