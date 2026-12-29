package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveGroupBlockedMember(t *testing.T) {
	compareCall(t, "removeGroupBlockedMember", func(ctx context.Context, c *Client, a arguments) error {
		return c.RemoveGroupBlockedMember(ctx, a.ids(0), arg[model.ID](a, 1))
	})
}
