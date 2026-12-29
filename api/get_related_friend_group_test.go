package api

import (
	"context"
	"testing"
)

func TestGetRelatedFriendGroup(t *testing.T) {
	compareCall(t, "getRelatedFriendGroup", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetRelatedFriendGroup(ctx, a.ids(0))
		return err
	})
}
