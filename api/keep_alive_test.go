package api

import (
	"context"
	"testing"
)

func TestKeepAlive(t *testing.T) {
	compareCall(t, "keepAlive", func(ctx context.Context, c *Client, a arguments) error {
		version, err := c.KeepAlive(ctx)
		if version != 7 {
			t.Error("wrong version", version)
		}
		return err
	})
}
