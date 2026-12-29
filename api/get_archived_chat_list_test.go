package api

import (
	"context"
	"testing"
)

func TestGetArchivedChatList(t *testing.T) {
	compareCall(t, "getArchivedChatList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetArchivedChatList(ctx)
		return err
	})
}
