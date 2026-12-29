package api

import (
	"context"
	"testing"
)

func TestGetStickerCategoryInfo(t *testing.T) {
	compareCall(t, "getStickerCategoryInfo", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetStickerCategoryInfo(ctx, arg[int](a, 0))
		return err
	})
}
