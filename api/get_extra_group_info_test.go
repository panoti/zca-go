package api

import (
	"context"
	"testing"
)

func TestGetExtraGroupInfo(t *testing.T) {
	compareCall(t, "getExtraGroupInfo", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetExtraGroupInfo(ctx, a.ids(0))
		return err
	})
}
