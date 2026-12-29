package api

import (
	"context"
	"testing"
)

func TestGetExtraFriendInfo(t *testing.T) {
	compareCall(t, "getExtraFriendInfo", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetExtraFriendInfo(ctx, a.ids(0))
		return err
	})
}
