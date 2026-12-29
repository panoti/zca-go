package api

import (
	"context"
	"testing"
)

func TestUpdateQuickMessage(t *testing.T) {
	compareCall(t, "updateQuickMessage", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[testQuickMessage](a, 0)
		_, err := c.UpdateQuickMessage(ctx, p.options(), arg[int](a, 1))
		return err
	})
}
