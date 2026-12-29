package api

import (
	"context"
	"testing"
)

func TestGetGiphyCategories(t *testing.T) {
	compareCall(t, "getGiphyCategories", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetGiphyCategories(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
