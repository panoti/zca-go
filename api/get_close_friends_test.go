package api

import (
	"context"
	"testing"
)

func TestGetCloseFriends(t *testing.T) {
	compareCall(t, "getCloseFriends", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetCloseFriends(ctx)
		return err
	})
}
