package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAcceptFriendRequest(t *testing.T) {
	compareCall(t, "acceptFriendRequest", func(ctx context.Context, c *Client, a arguments) error {
		return c.AcceptFriendRequest(ctx, arg[model.ID](a, 0))
	})
}
