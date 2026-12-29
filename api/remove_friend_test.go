package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveFriend(t *testing.T) {
	compareCall(t, "removeFriend", func(ctx context.Context, c *Client, a arguments) error {
		return c.RemoveFriend(ctx, arg[model.ID](a, 0))
	})
}
