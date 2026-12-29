package api

import (
	"context"
	"testing"
)

func TestGetPollDetail(t *testing.T) {
	compareCall(t, "getPollDetail", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetPollDetail(ctx, arg[int](a, 0))
		return err
	})
}
