package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestAddUserToGroup(t *testing.T) {
	compareCall(t, "addUserToGroup", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.AddUserToGroup(ctx, a.ids(0), arg[model.ID](a, 1))
		return err
	})
}
