package api

import (
	"context"
	"testing"
)

func TestGetPinConversations(t *testing.T) {
	compareCall(t, "getPinConversations", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetPinConversations(ctx)
		return err
	})
}
