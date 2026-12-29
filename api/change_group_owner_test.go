package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestChangeGroupOwner(t *testing.T) {
	compareCall(t, "changeGroupOwner", func(ctx context.Context, c *Client, a arguments) error {
		return c.ChangeGroupOwner(ctx, arg[model.ID](a, 0), arg[model.ID](a, 1))
	})
}
