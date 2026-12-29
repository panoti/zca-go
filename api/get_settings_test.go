package api

import (
	"context"
	"testing"
)

func TestGetSettings(t *testing.T) {
	compareCall(t, "getSettings", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetSettings(ctx)
		return err
	})
}
