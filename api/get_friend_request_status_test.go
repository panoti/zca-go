package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetFriendRequestStatus(t *testing.T) {
	compareCall(t, "getFriendRequestStatus", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetFriendRequestStatus(ctx, arg[model.ID](a, 0))
		return err
	})
}
