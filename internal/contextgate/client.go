package scenario002

import (
	"context"
	"time"
)

type Client struct{ calls int }

func (c *Client) Send(ctx context.Context, code string) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Millisecond):
		c.calls++
		return nil
	}
}
func (c *Client) Calls() int { return c.calls }
