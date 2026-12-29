package api

import (
	"context"
	"testing"
)

func TestGetHiddenConversations(t *testing.T) {
	compareCall(t, "getHiddenConversations", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetHiddenConversations(ctx)
		return err
	})
}
