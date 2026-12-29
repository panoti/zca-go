package api

import (
	"context"
	"testing"
)

func TestGetGroupInfo(t *testing.T) {
	compareCall(t, "getGroupInfo", func(ctx context.Context, c *Client, args arguments) error {
		_, err := c.GetGroupInfo(ctx, args.ids(0)...)
		return err
	})
}
