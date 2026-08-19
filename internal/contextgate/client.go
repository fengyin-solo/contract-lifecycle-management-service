package scenario002

import (
	"context"
	"time"
)

type Client struct{ calls int }

func (c *Client) Send(ctx context.Context, code string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(time.Millisecond):
		if code == "" {
			return context.Canceled
		}
		c.calls++
		return nil
	}
}
func (c *Client) Calls() int { return c.calls }
