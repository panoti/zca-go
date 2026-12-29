package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestLeaveGroup(t *testing.T) {
	compareCall(t, "leaveGroup", func(ctx context.Context, c *Client, a arguments) error {
		return c.LeaveGroup(ctx, arg[model.ID](a, 0), arg[bool](a, 1))
	})
}
