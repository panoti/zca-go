package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUndoFriendRequest(t *testing.T) {
	compareCall(t, "undoFriendRequest", func(ctx context.Context, c *Client, a arguments) error {
		return c.UndoFriendRequest(ctx, arg[model.ID](a, 0))
	})
}
