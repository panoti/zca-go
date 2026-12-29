package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestSendFriendRequest(t *testing.T) {
	compareCall(t, "sendFriendRequest", func(ctx context.Context, c *Client, a arguments) error {
		return c.SendFriendRequest(ctx, arg[string](a, 0), arg[model.ID](a, 1))
	})
}
