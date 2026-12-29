package api

import (
	"context"
	"testing"
)

func TestGetGroupInviteBoxList(t *testing.T) {
	compareCall(t, "getGroupInviteBoxList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetGroupInviteBoxList(ctx, arg[GroupInviteBoxListOptions](a, 0))
		return err
	})
}
