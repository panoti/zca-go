package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestReuseAvatar(t *testing.T) {
	compareCall(t, "reuseAvatar", func(ctx context.Context, c *Client, a arguments) error {
		return c.ReuseAvatar(ctx, arg[model.ID](a, 0))
	})
}
