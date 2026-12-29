package api

import (
	"context"
	"testing"
)

func TestUpdateAutoReply(t *testing.T) {
	compareCall(t, "updateAutoReply", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[struct {
			ID int
			AutoReplyOptions
		}](a, 0)
		_, err := c.UpdateAutoReply(ctx, p.ID, p.AutoReplyOptions)
		return err
	})
}
