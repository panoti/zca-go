package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestBlockUser(t *testing.T) {
	compareCall(t, "blockUser", func(ctx context.Context, c *Client, a arguments) error {
		return c.BlockUser(ctx, arg[model.ID](a, 0))
	})
}
