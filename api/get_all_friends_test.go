package api

import (
	"context"
	"testing"
)

func TestGetAllFriends(t *testing.T) {
	compareCall(t, "getAllFriends", func(ctx context.Context, c *Client, args arguments) error {
		var o GetAllFriendsOptions
		args.read(0, &o.Count)
		args.read(1, &o.Page)
		args.read(2, &o.AvatarSize)
		_, err := c.GetAllFriends(ctx, o)
		return err
	})
}
