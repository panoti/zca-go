package api

import (
	"context"
	"testing"
)

func TestDeleteAvatar(t *testing.T) {
	compareCall(t, "deleteAvatar", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.DeleteAvatar(ctx, a.ids(0)...)
		return err
	})
}
