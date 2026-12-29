package api

import (
	"context"
	"testing"
)

func TestGetAliasList(t *testing.T) {
	compareCall(t, "getAliasList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetAliasList(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
