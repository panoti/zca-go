package api

import (
	"context"
	"testing"
)

func TestGetMute(t *testing.T) {
	compareCall(t, "getMute", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetMute(ctx)
		return err
	})
}
