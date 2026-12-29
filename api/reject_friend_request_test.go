package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRejectFriendRequest(t *testing.T) {
	compareCall(t, "rejectFriendRequest", func(ctx context.Context, c *Client, a arguments) error {
		return c.RejectFriendRequest(ctx, arg[model.ID](a, 0))
	})
}
