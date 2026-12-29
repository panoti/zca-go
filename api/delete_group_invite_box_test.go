package api

import (
	"context"
	"testing"
)

func TestDeleteGroupInviteBox(t *testing.T) {
	compareCall(t, "deleteGroupInviteBox", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.DeleteGroupInviteBox(ctx, a.ids(0), arg[bool](a, 1))
		return err
	})
}
