package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestRemoveUserFromGroup(t *testing.T) {
	compareCall(t, "removeUserFromGroup", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.RemoveUserFromGroup(ctx, a.ids(0), arg[model.ID](a, 1))
		return err
	})
}
