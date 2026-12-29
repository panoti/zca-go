package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetAvatarUrlProfile(t *testing.T) {
	compareCall(t, "getAvatarUrlProfile", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetAvatarURLProfile(ctx, a.ids(0), arg[model.AvatarSize](a, 1))
		return err
	})
}
