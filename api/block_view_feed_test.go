package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestBlockViewFeed(t *testing.T) {
	compareCall(t, "blockViewFeed", func(ctx context.Context, c *Client, a arguments) error {
		return c.BlockViewFeed(ctx, arg[bool](a, 0), arg[model.ID](a, 1))
	})
}
