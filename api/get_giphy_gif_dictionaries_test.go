package api

import (
	"context"
	"testing"
)

func TestGetGiphyGifDictionaries(t *testing.T) {
	compareCall(t, "getGiphyGifDictionaries", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetGiphyGifDictionaries(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
