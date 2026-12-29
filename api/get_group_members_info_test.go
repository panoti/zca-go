package api

import (
	"context"
	"testing"
)

func TestGetGroupMembersInfo(t *testing.T) {
	compareCall(t, "getGroupMembersInfo", func(ctx context.Context, c *Client, args arguments) error {
		_, err := c.GetGroupMembersInfo(ctx, args.ids(0)...)
		return err
	})
}
