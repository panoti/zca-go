package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestJoinGroupInviteBox(t *testing.T) {
	compareCall(t, "joinGroupInviteBox", func(ctx context.Context, c *Client, a arguments) error {
		return c.JoinGroupInviteBox(ctx, arg[model.ID](a, 0))
	})
}
