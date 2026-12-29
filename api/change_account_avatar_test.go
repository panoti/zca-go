package api

import (
	"context"
	"testing"
)

func TestChangeAccountAvatar(t *testing.T) {
	compareCall(t, "changeAccountAvatar", func(ctx context.Context, c *Client, a arguments) error {
		return c.ChangeAccountAvatar(ctx, arg[*testFile](a, 0).source())
	})
}
