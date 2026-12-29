package api

import (
	"context"
	"testing"
)

func TestLockPoll(t *testing.T) {
	compareCall(t, "lockPoll", func(ctx context.Context, c *Client, a arguments) error {
		return c.LockPoll(ctx, arg[int](a, 0))
	})
}
