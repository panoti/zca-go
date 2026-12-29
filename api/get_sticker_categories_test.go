package api

import (
	"context"
	"testing"
)

func TestGetStickerCategories(t *testing.T) {
	compareCall(t, "getStickerCategories", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetStickerCategories(ctx)
		return err
	})
}
