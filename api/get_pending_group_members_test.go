package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetPendingGroupMembers(t *testing.T) {
	compareCall(t, "getPendingGroupMembers", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetPendingGroupMembers(ctx, arg[model.ID](a, 0))
		return err
	})
}
