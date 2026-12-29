package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetMiniProfiles(t *testing.T) {
	compareCall(t, "getMiniProfiles", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetMiniProfiles(ctx, a.ids(0), arg[model.AvatarSize](a, 1))
		return err
	})
}
