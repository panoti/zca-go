package api

import (
	"context"
	"testing"
)

func TestGetAutoDeleteChat(t *testing.T) {
	compareCall(t, "getAutoDeleteChat", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetAutoDeleteChat(ctx)
		return err
	})
}
