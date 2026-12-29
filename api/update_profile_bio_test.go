package api

import (
	"context"
	"testing"
)

func TestUpdateProfileBio(t *testing.T) {
	compareCall(t, "updateProfileBio", func(ctx context.Context, c *Client, a arguments) error {
		return c.UpdateProfileBio(ctx, arg[string](a, 0))
	})
}
