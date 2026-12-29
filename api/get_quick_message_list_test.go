package api

import (
	"context"
	"testing"
)

func TestGetQuickMessageList(t *testing.T) {
	compareCall(t, "getQuickMessageList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetQuickMessageList(ctx)
		return err
	})
}
