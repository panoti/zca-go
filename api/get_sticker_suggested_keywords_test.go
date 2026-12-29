package api

import (
	"context"
	"testing"
)

func TestGetStickerSuggestedKeywords(t *testing.T) {
	compareCall(t, "getStickerSuggestedKeywords", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetStickerSuggestedKeywords(ctx)
		return err
	})
}
