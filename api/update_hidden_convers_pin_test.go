package api

import (
	"context"
	"testing"
)

func TestUpdateHiddenConversPin(t *testing.T) {
	compareCall(t, "updateHiddenConversPin", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateHiddenConversPin(ctx, arg[string](a, 0))
	})
}
