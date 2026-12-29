package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetMultiUsersByPhones(t *testing.T) {
	compareCall(t, "getMultiUsersByPhones", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetMultiUsersByPhones(ctx, arg[[]string](a, 0), arg[model.AvatarSize](a, 1))
		return err
	})
}
