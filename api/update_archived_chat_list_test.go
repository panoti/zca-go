package api

import (
	"context"
	"testing"
)

func TestUpdateArchivedChatList(t *testing.T) {
	compareCall(t, "updateArchivedChatList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.UpdateArchivedChatList(ctx, arg[bool](a, 0), arg[[]Conversation](a, 1)...)
		return err
	})
}
