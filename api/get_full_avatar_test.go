package api

import (
	"context"
	"testing"

	"github.com/panoti/zca-go/model"
)

func TestGetFullAvatar(t *testing.T) {
	compareCall(t, "getFullAvatar", func(ctx context.Context, c *Client, a arguments) error {
		_, err := c.GetFullAvatar(ctx, arg[model.ID](a, 0))
		return err
	})
}
