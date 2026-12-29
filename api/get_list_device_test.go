package api

import (
	"context"
	"testing"
)

func TestGetListDevice(t *testing.T) {
	compareCall(t, "getListDevice", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetListDevice(ctx)
		return err
	})
}
