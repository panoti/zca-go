package api

import (
	"context"
	"testing"
)

func TestGetAutoReplyList(t *testing.T) {
	compareCall(t, "getAutoReplyList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetAutoReplyList(ctx)
		return err
	})
}
