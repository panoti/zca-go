package api

import (
	"context"
	"slices"
	"testing"
)

func TestGetStickers(t *testing.T) {
	compareCall(t, "getStickers", func(ctx context.Context, c *Client, a arguments) error {
		ids, err := c.GetStickers(ctx, arg[string](a, 0))
		if err == nil && !slices.Equal(ids, []int{7, 8}) {
			t.Error("wrong ids", ids)
		}
		return err
	})
}
