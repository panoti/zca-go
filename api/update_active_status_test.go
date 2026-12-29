package api

import (
	"context"
	"testing"
)

func TestUpdateActiveStatus(t *testing.T) {
	compareCall(t, "updateActiveStatus", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateActiveStatus(ctx, arg[bool](a, 0))
	})
}
