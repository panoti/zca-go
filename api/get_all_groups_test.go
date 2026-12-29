package api

import (
	"context"
	"testing"
)

func TestGetAllGroups(t *testing.T) {
	compareCall(t, "getAllGroups", func(ctx context.Context, c *Client, _ arguments) error {
		_, err := c.GetAllGroups(ctx)
		return err
	})
}
