package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestFindUserByUsername(t *testing.T) {
	compareCall(t, "findUserByUsername", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.FindUserByUsername(ctx, arg[string](a, 0), arg[model.AvatarSize](a, 1))
		return err
	})
}
