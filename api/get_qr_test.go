package api

import (
	"context"
	"testing"
)

func TestGetQR(t *testing.T) {
	compareCall(t, "getQR", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetQR(ctx, a.ids(0))
		return err
	})
}
