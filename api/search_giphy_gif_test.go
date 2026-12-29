package api

import (
	"context"
	"testing"
)

func TestSearchGiphyGif(t *testing.T) {
	compareCall(t, "searchGiphyGif", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.SearchGiphyGif(ctx, arg[string](a, 0), arg[int](a, 1), arg[int](a, 2))
		return err
	})
}
