package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetUserInfo(t *testing.T) {
	compareCall(t, "getUserInfo", func(ctx context.Context, c *Client, args arguments) error {
		var size model.AvatarSize
		args.read(1, &size)
		_, err := c.GetUserInfo(ctx, args.ids(0), size)
		return err
	})
}
