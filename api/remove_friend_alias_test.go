package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveFriendAlias(t *testing.T) {
	compareCall(t, "removeFriendAlias", func(ctx context.Context, c *Client, a arguments) error {
		return c.RemoveFriendAlias(ctx, arg[model.ID](a, 0))
	})
}
