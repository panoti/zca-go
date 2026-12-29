package api

import (
	"context"
	"testing"
)

func TestScanURL(t *testing.T) {
	compareCall(t, "scanURL", func(ctx context.Context, c *Client, a arguments) error {
		safe, err := c.ScanURL(ctx, arg[string](a, 0))
		if !safe {
			t.Error("not safe")
		}
		return err
	})
}
