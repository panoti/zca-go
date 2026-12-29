package api

import (
	"context"
	"testing"
)

func TestSharePoll(t *testing.T) {
	compareCall(t, "sharePoll", func(ctx context.Context, c *Client, a arguments) error {
		return c.SharePoll(ctx, arg[int](a, 0))
	})
}
