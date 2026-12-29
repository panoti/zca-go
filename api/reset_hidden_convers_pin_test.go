package api

import (
	"context"
	"testing"
)

func TestResetHiddenConversPin(t *testing.T) {
	compareCall(t, "resetHiddenConversPin", func(ctx context.Context, c *Client, a arguments) error {
		return c.ResetHiddenConversPin(ctx)
	})
}
