package api

import (
	"context"
	"testing"
)

func TestGetGiphyGifTrending(t *testing.T) {
	compareCall(t, "getGiphyGifTrending", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetGiphyGifTrending(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
