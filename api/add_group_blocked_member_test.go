package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAddGroupBlockedMember(t *testing.T) {
	compareCall(t, "addGroupBlockedMember", func(ctx context.Context, c *Client, a arguments) error {
		return c.AddGroupBlockedMember(ctx, a.ids(0), arg[model.ID](a, 1))
	})
}
