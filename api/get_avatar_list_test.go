package api

import (
	"context"
	"testing"
)

func TestGetAvatarList(t *testing.T) {
	compareCall(t, "getAvatarList", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetAvatarList(ctx, arg[int](a, 0), arg[int](a, 1))
		return err
	})
}
