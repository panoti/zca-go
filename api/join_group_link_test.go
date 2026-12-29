package api

import (
	"context"
	"testing"
)

func TestJoinGroupLink(t *testing.T) {
	compareCall(t, "joinGroupLink", func(ctx context.Context, c *Client, a arguments) error {
		return c.JoinGroupLink(ctx, arg[string](a, 0))
	})
}
