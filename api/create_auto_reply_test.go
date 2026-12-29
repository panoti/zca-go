package api

import (
	"context"
	"testing"
)

func TestCreateAutoReply(t *testing.T) {
	compareCall(t, "createAutoReply", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.CreateAutoReply(ctx, arg[AutoReplyOptions](a, 0))
		return err
	})
}
