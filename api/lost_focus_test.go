package api

import (
	"context"
	"testing"
)

func TestLostFocus(t *testing.T) {
	compareCall(t, "lostFocus", func(ctx context.Context, c *Client, a arguments) error {
		return c.LostFocus(ctx)
	})
}
