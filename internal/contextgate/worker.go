package scenario002

import "context"

type Worker struct{ client *Client }

func NewWorker(c *Client) *Worker { return &Worker{client: c} }
func (w *Worker) Run(ctx context.Context, req Request) error {
	for i := 0; i < req.Steps; i++ {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := w.client.Send(ctx, req.Code); err != nil {
			return err
		}
	}
	return nil
}
