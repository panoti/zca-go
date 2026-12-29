package api

import (
	"context"
	"testing"
)

func TestGetStickerCategoryDetail(t *testing.T) {
	compareCall(t, "getStickerCategoryDetail", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetStickerCategoryDetail(ctx, arg[int](a, 0))
		return err
	})
}
