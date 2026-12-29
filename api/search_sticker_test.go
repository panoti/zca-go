package api

import (
	"context"
	"testing"
)

func TestSearchSticker(t *testing.T) {
	compareCall(t, "searchSticker", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SearchSticker(ctx, arg[string](a, 0), arg[int](a, 1))
		return err
	})
}
