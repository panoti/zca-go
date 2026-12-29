package api

import (
	"context"
	"testing"
)

func TestRemoveQuickMessage(t *testing.T) {
	compareCall(t, "removeQuickMessage", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.RemoveQuickMessage(ctx, arg[[]int](a, 0)...)
		return err
	})
}
