package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestUnblockUser(t *testing.T) {
	compareCall(t, "unblockUser", func(ctx context.Context, c *Client, a arguments) error {
		return c.UnblockUser(ctx, arg[model.ID](a, 0))
	})
}
