package api

import (
	"context"
	"testing"
)

func TestGetSentFriendRequest(t *testing.T) {
	compareCall(t, "getSentFriendRequest", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetSentFriendRequest(ctx)
		return err
	})
}
