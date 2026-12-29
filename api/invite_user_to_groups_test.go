package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestInviteUserToGroups(t *testing.T) {
	compareCall(t, "inviteUserToGroups", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.InviteUserToGroups(ctx, arg[model.ID](a, 0), a.ids(1))
		return err
	})
}
