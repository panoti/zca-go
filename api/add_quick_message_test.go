package api

import (
	"context"
	"testing"
)

func TestAddQuickMessage(t *testing.T) {
	compareCall(t, "addQuickMessage", func(ctx context.Context, c *Client, a arguments) error {
		p := arg[testQuickMessage](a, 0)
		_, err := c.AddQuickMessage(ctx, p.options())
		return err
	})
}
