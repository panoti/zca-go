package api

import (
	"context"
	"testing"
)

func TestDeleteAutoReply(t *testing.T) {
	compareCall(t, "deleteAutoReply", func(ctx context.Context, c *Client, a arguments) error {
		return c.DeleteAutoReply(ctx, arg[int](a, 0))
	})
}
