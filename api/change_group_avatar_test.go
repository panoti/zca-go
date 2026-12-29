package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestChangeGroupAvatar(t *testing.T) {
	compareCall(t, "changeGroupAvatar", func(ctx context.Context, c *Client, a arguments) error {
		return c.ChangeGroupAvatar(ctx, arg[*testFile](a, 0).source(), arg[model.ID](a, 1))
	})
}
